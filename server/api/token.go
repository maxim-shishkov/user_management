package api

import (
	"fmt"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwt"
)

func (s *Service) CreateToken(subject string, ttl time.Duration) (string, error) {
	tok, err := jwt.NewBuilder().
		Subject(subject).
		IssuedAt(time.Now()).
		Expiration(time.Now().Add(ttl)).
		Build()
	if err != nil {
		return "", fmt.Errorf("failed to build token: %w", err)
	}

	signed, err := jwt.Sign(tok, jwt.WithKey(jwa.HS256, []byte(s.secretKey)))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return string(signed), nil
}

func (s *Service) ParseToken(tokenStr string) (string, error) {
	tok, err := jwt.Parse([]byte(tokenStr), jwt.WithKey(jwa.HS256, []byte(s.secretKey)))
	if err != nil {
		return "", fmt.Errorf("failed to parse token: %w", err)
	}

	return tok.Subject(), nil
}
