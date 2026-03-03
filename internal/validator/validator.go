package validator

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrAgeTooLow        = errors.New("user must be at least 18 years old")
	ErrPasswordTooShort = errors.New("password must be at least 8 characters")
)

func ValidateUserRegistration(age int, password string) error {
	if age < 18 {
		return ErrAgeTooLow
	}

	if len(strings.TrimSpace(password)) < 8 {
		return ErrPasswordTooShort
	}

	return nil
}

func ValidateOrderRequest(items map[string]int) error {
	if len(items) == 0 {
		return errors.New("order must contain at least one product")
	}

	for id, qty := range items {
		if strings.TrimSpace(id) == "" {
			return errors.New("product id is required")
		}

		if qty <= 0 {
			return fmt.Errorf("quantity for product %s must be positive", id)
		}
	}
	return nil
}
