package mailer

import "context"

type Client interface {
	SendActivation(
		ctx context.Context,
		email string,
		username string,
		token string,
	) error
}
