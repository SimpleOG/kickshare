package domain

import (
	"net/mail"
	"strings"
)

func NormalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func ValidateEmail(s string) error {
	if len(s) < 3 || len(s) > 254 {
		return ErrInvalidEmail
	}
	if _, err := mail.ParseAddress(s); err != nil {
		return ErrInvalidEmail
	}
	return nil
}

func ValidatePassword(s string) error {
	if len(s) < 8 || len(s) > 72 {
		return ErrWeakPassword
	}
	return nil
}
