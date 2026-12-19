package store

import "golang.org/x/crypto/bcrypt"

type password struct {
	text *string
	hash []byte
}

func (p *password) Set(text string) error {
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(text),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return err
	}

	p.hash = hash

	return nil
}

func (p *password) Matches(text string) (bool, error) {
	err := bcrypt.CompareHashAndPassword(
		p.hash,
		[]byte(text),
	)

	switch err {
	case nil:
		return true, nil

	case bcrypt.ErrMismatchedHashAndPassword:
		return false, nil

	default:
		return false, err
	}
}
