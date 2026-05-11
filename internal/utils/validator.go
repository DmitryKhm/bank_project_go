package utils

import (
	"errors"
	"regexp"
)

var emailRx = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func ValidateEmail(email string) error {
	if !emailRx.MatchString(email) {
		return errors.New("invalid email")
	}
	return nil
}
func ValidatePassword(p string) error {
	if len(p) < 6 {
		return errors.New("password must contain at least 6 characters")
	}
	return nil
}
func ValidateAmount(a float64) error {
	if a <= 0 {
		return errors.New("amount must be positive")
	}
	return nil
}
