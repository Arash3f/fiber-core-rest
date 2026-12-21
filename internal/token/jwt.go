package token

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	TypeAccess  = "access"
	TypeRefresh = "refresh"
)

// Claims is the application payload. Access and refresh share the secret;
// Type is what keeps one from being used as the other.
type Claims struct {
	ID       string `json:"id"`
	Username string `json:"username,omitempty"`
	Type     string `json:"type"`
	jwt.RegisteredClaims
}

// Service signs and checks HS256 tokens.
type Service struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func New(secret string, accessTTL, refreshTTL time.Duration) *Service {
	return &Service{secret: []byte(secret), accessTTL: accessTTL, refreshTTL: refreshTTL}
}

func (s *Service) SignAccess(id, username string) (string, error) {
	return s.sign(id, username, TypeAccess, s.accessTTL)
}

func (s *Service) SignRefresh(id, username string) (string, error) {
	return s.sign(id, username, TypeRefresh, s.refreshTTL)
}

func (s *Service) sign(id, username, typ string, ttl time.Duration) (string, error) {
	now := time.Now()
	// ID (jti) makes every signed token unique even when issued in the same second,
	// so refresh rotation always replaces the stored Argon2 hash with a different value.
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		ID:       id,
		Username: username,
		Type:     typ,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	})
	signed, err := token.SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("sign jwt: %w", err)
	}
	return signed, nil
}

// Parse verifies the signature and expiry. typ, when non-empty, must match the type claim.
// A mismatch or any verification failure returns ErrInvalid.
func (s *Service) Parse(raw, typ string) (Claims, error) {
	claims := Claims{}
	parser := jwt.NewParser(jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	_, err := parser.ParseWithClaims(raw, &claims, func(token *jwt.Token) (any, error) {
		return s.secret, nil
	})
	if err != nil || (typ != "" && claims.Type != typ) {
		return Claims{}, ErrInvalid
	}
	if claims.ID == "" {
		return Claims{}, ErrInvalid
	}
	return claims, nil
}

// ErrInvalid is a bad, expired, or wrong-type token.
var ErrInvalid = errors.New("invalid token")
