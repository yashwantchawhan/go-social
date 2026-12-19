package mailer

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"html/template"
	"net/url"
	"strings"
	"time"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

//go:embed templates/activation.html
var activationHTML string

type SendGridMailer struct {
	client      *sendgrid.Client
	from        *mail.Email
	template    *template.Template
	frontendURL string
}

func NewSendGrid(
	apiKey string,
	fromEmail string,
	fromName string,
	frontendURL string,
) (*SendGridMailer, error) {

	if apiKey == "" || fromEmail == "" {
		return nil, fmt.Errorf(
			"missing mailer configuration",
		)
	}

	tmpl, err := template.New("activation").
		Parse(activationHTML)

	if err != nil {
		return nil, err
	}

	return &SendGridMailer{
		client: sendgrid.NewSendClient(apiKey),
		from: mail.NewEmail(
			fromName,
			fromEmail,
		),
		template:    tmpl,
		frontendURL: frontendURL,
	}, nil
}

func (s *SendGridMailer) SendActivation(
	ctx context.Context,
	email string,
	username string,
	token string,
) error {

	// Step 1: Generate activation URL.
	activationURL := fmt.Sprintf(
		"%s/activate?token=%s",
		strings.TrimRight(s.frontendURL, "/"),
		url.QueryEscape(token),
	)

	// Step 2: Prepare template data.
	data := struct {
		Username      string
		ActivationURL string
	}{
		Username:      username,
		ActivationURL: activationURL,
	}

	// Step 3: Render HTML.
	var body bytes.Buffer

	if err := s.template.Execute(
		&body,
		data,
	); err != nil {
		return fmt.Errorf(
			"failed to render activation email: %w",
			err,
		)
	}

	// Step 4: Create recipient.
	to := mail.NewEmail(username, email)

	// Step 5: Create email message.
	message := mail.NewSingleEmail(
		s.from,
		"Activate your account",
		to,
		"Activate your account: "+activationURL,
		body.String(),
	)

	// Step 6: Disable click tracking for security.
	trackingSettings := mail.NewTrackingSettings()

	clickTracking := mail.NewClickTrackingSetting()
	clickTracking.SetEnable(false)
	clickTracking.SetEnableText(false)

	trackingSettings.SetClickTracking(clickTracking)
	message.SetTrackingSettings(trackingSettings)

	// Step 7: Send with retry.
	return s.sendWithRetry(ctx, message)
}

func (s *SendGridMailer) sendWithRetry(
	ctx context.Context,
	message *mail.SGMailV3,
) error {

	const maxAttempts = 3

	var lastErr error

	for attempt := 1; attempt <= maxAttempts; attempt++ {

		if err := ctx.Err(); err != nil {
			return err
		}

		attemptCtx, cancel := context.WithTimeout(
			ctx,
			5*time.Second,
		)

		response, err := s.client.SendWithContext(
			attemptCtx,
			message,
		)

		cancel()

		if err == nil {

			if response.StatusCode == 202 {
				return nil
			}

			lastErr = fmt.Errorf(
				"sendgrid returned status %d: %s",
				response.StatusCode,
				response.Body,
			)

			// Retry only temporary HTTP failures.
			if response.StatusCode != 429 &&
				response.StatusCode < 500 {
				return lastErr
			}

		} else {
			lastErr = err
		}

		if attempt == maxAttempts {
			break
		}

		// Exponential backoff: 1s, 2s.
		delay := time.Second *
			time.Duration(1<<(attempt-1))

		timer := time.NewTimer(delay)

		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()

		case <-timer.C:
		}
	}

	return fmt.Errorf(
		"email sending failed after %d attempts: %w",
		maxAttempts,
		lastErr,
	)
}
