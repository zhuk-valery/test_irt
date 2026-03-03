package service

import (
	"context"
	"errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"test_irt/internal/domain"
	sdto "test_irt/internal/service/dto"
	"test_irt/internal/service/mocks"
	"test_irt/internal/validator"
	"test_irt/pkg/auth"
	"testing"
	"time"
)

func TestAuthService_Register(t *testing.T) {
	tests := []struct {
		name      string
		input     sdto.RegisterUserInput
		setupMock func(m *mocks.UserManager)
		err       error
	}{
		{
			name:  "validation error when age is too low",
			input: sdto.RegisterUserInput{FirstName: "A", LastName: "B", Age: 17, Password: "12345678"},
			err:   validator.ErrAgeTooLow,
		},
		{
			name:  "repository create error",
			input: sdto.RegisterUserInput{FirstName: "Ivan", LastName: "Petrov", Age: 20, Password: "strongpass"},
			setupMock: func(m *mocks.UserManager) {
				m.On("CreateUser", mock.Anything, mock.AnythingOfType("domain.User")).Return(errors.New("db error")).Once()
			},
			err: errors.New("db error"),
		},
		{
			name:  "successful registration",
			input: sdto.RegisterUserInput{FirstName: "Ivan", LastName: "Petrov", Age: 20, Password: "strongpass"},
			setupMock: func(m *mocks.UserManager) {
				m.On("CreateUser", mock.Anything, mock.AnythingOfType("domain.User")).Return(nil).Once()
			},
			err: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := mocks.NewUserManager(t)
			if tt.setupMock != nil {
				tt.setupMock(users)
			}

			svc := NewAuthService(users, auth.NewOAuthManager("secret", time.Hour))
			res, err := svc.Register(context.Background(), tt.input)

			if tt.err != nil {
				assert.ErrorContains(t, err, tt.err.Error())
				assert.Empty(t, res.ID)
				return
			}

			require.NoError(t, err)
			assert.NotEmpty(t, res.ID)
			assert.Equal(t, "Ivan Petrov", res.FullName)
		})
	}
}

func TestAuthService_Token(t *testing.T) {
	hashed, err := bcrypt.GenerateFromPassword([]byte("strongpass"), bcrypt.DefaultCost)
	require.NoError(t, err)

	validUser := domain.User{
		ID:           "user-1",
		FullName:     "Ivan Petrov",
		PasswordHash: string(hashed),
	}

	tests := []struct {
		name      string
		input     sdto.LoginInput
		setupMock func(m *mocks.UserManager)
		err       error
	}{
		{
			name:  "user not found",
			input: sdto.LoginInput{Username: "missing", Password: "strongpass"},
			setupMock: func(m *mocks.UserManager) {
				m.On("GetByFullName", mock.Anything, "missing").Return(domain.User{}, errors.New("not found")).Once()
			},
			err: ErrUnauthorized,
		},
		{
			name:  "invalid password",
			input: sdto.LoginInput{Username: "Ivan", Password: "wrongpass"},
			setupMock: func(m *mocks.UserManager) {
				m.On("GetByFullName", mock.Anything, "Ivan").Return(validUser, nil).Once()
			},
			err: ErrUnauthorized,
		},
		{
			name:  "success",
			input: sdto.LoginInput{Username: "Ivan", Password: "strongpass"},
			setupMock: func(m *mocks.UserManager) {
				m.On("GetByFullName", mock.Anything, "Ivan").Return(validUser, nil).Once()
			},
			err: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := mocks.NewUserManager(t)
			tt.setupMock(users)

			svc := NewAuthService(users, auth.NewOAuthManager("secret", time.Hour))
			res, err := svc.Token(context.Background(), tt.input)

			if tt.err != nil {
				assert.ErrorIs(t, err, tt.err)
				assert.Empty(t, res.AccessToken)
				return
			}

			require.NoError(t, err)
			assert.NotEmpty(t, res.AccessToken)
			assert.Equal(t, "Bearer", res.TokenType)
			assert.Greater(t, res.ExpiresIn, 0)
		})
	}
}
