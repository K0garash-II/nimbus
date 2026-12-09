package validation

import "unicode/utf8"

func ValidatePassword(password string) error {
	if utf8.RuneCountInString(password) < 15 || len(password) > 72 {
		return ErrInvalidPassword
	}

	return nil
}
