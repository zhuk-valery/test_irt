package validator

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestValidateUserRegistration(t *testing.T) {
	tests := []struct {
		name     string
		age      int
		password string
		err      error
	}{
		{
			name:     "age too low",
			age:      17,
			password: "12345678",
			err:      ErrAgeTooLow,
		},
		{
			name:     "password too short",
			age:      18,
			password: "1234",
			err:      ErrPasswordTooShort,
		},
		{
			name:     "valid",
			age:      20,
			password: "12345678",
			err:      nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateUserRegistration(tt.age, tt.password)
			if tt.err != nil {
				assert.ErrorIs(t, err, tt.err)
				return
			}
			assert.NoError(t, err)
		})
	}
}

func TestValidateOrderRequest(t *testing.T) {
	tests := []struct {
		name  string
		items map[string]int
		err   string
	}{
		{
			name:  "empty order",
			items: map[string]int{},
			err:   "order must contain at least one product",
		},
		{
			name: "blank product id",
			items: map[string]int{
				"  ": 1,
			},
			err: "product id is required",
		},
		{
			name: "non-positive quantity",
			items: map[string]int{
				"product-1": 0,
			},
			err: "quantity for product product-1 must be positive",
		},
		{
			name: "valid order",
			items: map[string]int{
				"product-1": 2,
				"product-2": 1,
			},
			err: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateOrderRequest(tt.items)
			if tt.err != "" {
				assert.EqualError(t, err, tt.err)
				return
			}
			assert.NoError(t, err)
		})
	}
}
