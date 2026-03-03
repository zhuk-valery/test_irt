package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"test_irt/internal/domain"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"test_irt/internal/service/dto"
	"test_irt/internal/validator"
	"test_irt/pkg/auth"
)

type AuthService struct {
	users UserManager
	oauth *auth.OAuthManager
}

func NewAuthService(users UserManager, oauth *auth.OAuthManager) *AuthService {
	return &AuthService{users: users, oauth: oauth}
}

func (s *AuthService) Register(ctx context.Context, input dto.RegisterUserInput) (dto.RegisterUserOutput, error) {
	if err := validator.ValidateUserRegistration(input.Age, input.Password); err != nil {
		return dto.RegisterUserOutput{}, fmt.Errorf("validate user: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return dto.RegisterUserOutput{}, fmt.Errorf("generate hash: %w", err)
	}

	id := uuid.NewString()
	user := RegisterInputToUser(input, string(hash), id)
	if err := s.users.CreateUser(ctx, user); err != nil {
		return dto.RegisterUserOutput{}, fmt.Errorf("create user: %w", err)
	}

	return dto.RegisterUserOutput{ID: id, FullName: user.FullName}, nil
}

func (s *AuthService) Token(ctx context.Context, input dto.LoginInput) (dto.TokenOutput, error) {
	user, err := s.users.GetByFullName(ctx, input.Username)
	if err != nil {
		return dto.TokenOutput{}, ErrUnauthorized
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		return dto.TokenOutput{}, errors.Join(ErrUnauthorized, fmt.Errorf("compare hash: %w", err))
	}

	tkn, exp, err := s.oauth.GenerateToken(user.ID, user.FullName)
	if err != nil {
		return dto.TokenOutput{}, fmt.Errorf("generate token: %w", err)
	}

	return dto.TokenOutput{AccessToken: tkn, TokenType: "Bearer", ExpiresIn: exp}, nil
}

func RegisterInputToUser(input dto.RegisterUserInput, passwordHash string, id string) domain.User {
	return domain.User{
		ID:           id,
		FirstName:    input.FirstName,
		LastName:     input.LastName,
		FullName:     strings.TrimSpace(input.FirstName + " " + input.LastName),
		Age:          input.Age,
		IsMarried:    input.IsMarried,
		PasswordHash: passwordHash,
	}
}
