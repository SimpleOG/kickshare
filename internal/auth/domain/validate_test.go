package domain

import "testing"

func TestValidateEmail(t *testing.T) {
	cases := []struct {
		name  string
		email string
		valid bool
	}{
		{"обычный", "a@b.ru", true},
		{"с точками", "vasya.pupkin@mail.example.com", true},
		{"без собаки", "abc", false},
		{"пустой", "", false},
		{"только собака", "@", false},
		{"два раза собака", "a@@b.ru", false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := ValidateEmail(c.email)
			if c.valid && err != nil {
				t.Errorf("ожидали валидный, получили ошибку: %v", err)
			}
			if !c.valid && err == nil {
				t.Errorf("ожидали ошибку, получили nil")
			}
		})
	}
}

func TestNormalizeEmail(t *testing.T) {
	got := NormalizeEmail("  Vasya@Mail.RU ")
	if got != "vasya@mail.ru" {
		t.Errorf("получили %q", got)
	}
}
