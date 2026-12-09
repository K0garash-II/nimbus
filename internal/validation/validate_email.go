package validation

import (
	"net/mail"
	"strings"
)

func ValidateEmail(email string) (string, error) {
	email = strings.TrimSpace(email)

	if email == "" || len(email) > 254 {
		return "", ErrInvalidEmail
	}

	parsedEmail, err := mail.ParseAddress(email)
	if err != nil || parsedEmail.Address != email {
		return "", ErrInvalidEmail
	}

	return strings.ToLower(email), nil
}
