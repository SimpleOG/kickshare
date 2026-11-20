package domain

import (
	"net/mail"
	"strings"
)

// NormalizeEmail приводит email к каноническому виду,
// чтобы " Vasya@Mail.ru " и "vasya@mail.ru" были одним и тем же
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
	// Сначала набор символов: после этой проверки байт == символ,
	// и длину можно считать обычным len() без сюрпризов.
	for i := 0; i < len(s); i++ {
		c := s[i]
		// Без пробелов и прочего мусора, а так же только ascii
		if c < '!' || c > '~' {
			return ErrPasswordCharset
		}
	}

	if len(s) < 8 || len(s) > 72 {
		return ErrWeakPassword
	}

	return nil
}
