package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type OAuthManager struct {
	secret []byte
	ttl    time.Duration
}

func NewOAuthManager(secret string, ttl time.Duration) *OAuthManager {
	return &OAuthManager{secret: []byte(secret), ttl: ttl}
}

func (m *OAuthManager) GenerateToken(userID, fullName string) (string, int, error) {
	expiresAt := time.Now().Add(m.ttl)
	claims := jwt.MapClaims{"sub": userID, "name": fullName, "exp": expiresAt.Unix(), "scope": "user"}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)

	if err != nil {
		return "", 0, err
	}

	return signed, int(m.ttl.Seconds()), nil
}

func (m *OAuthManager) ParseToken(raw string) (string, error) {
	tok, err := jwt.Parse(raw, func(token *jwt.Token) (any, error) { return m.secret, nil })
	if err != nil || !tok.Valid {
		return "", errors.New("invalid token")
	}

	claims, ok := tok.Claims.(jwt.MapClaims)
	if !ok {
		return "", errors.New("invalid claims")
	}

	sub, _ := claims["sub"].(string)
	if sub == "" {
		return "", errors.New("subject claim not found")
	}

	return sub, nil
}
