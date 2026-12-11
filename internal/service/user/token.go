package user

import (
	"errors"
	"fmt"
	"time"

	"folderstructure/internal/constant/entity"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type accessClaims struct {
	Role string `json:"role"`
	// UserId uuid.UUID `json:"uid"`
	jwt.RegisteredClaims
}

type refreshClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

type AuthenticatedUser struct {
	ID   uuid.UUID
	Role string
}

type TokenIssuer struct {
	secret []byte
	ttl    time.Duration
}

func NewTokenIssuer(secret []byte, ttl time.Duration) (*TokenIssuer, error) {
	if len(secret) < 32 {
		return nil, errors.New("JWT secret must be at least 32 bytes")
	}
	if ttl <= 0 {
		return nil, errors.New("JWT lifetime must be positive")
	}

	return &TokenIssuer{secret: secret, ttl: ttl}, nil
}

func (i *TokenIssuer) Issue(user *entity.User) (string, string, time.Time, error) {
	expiresAt := time.Now().Add(i.ttl)
	claims := accessClaims{
		Role: user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID.String(),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			Issuer:    "folderstructure",
		},
	}

	// expiresAt := time.Now().Add(i.ttl)
	claimsRefresh := refreshClaims{
		Role: user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID.String(),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			Issuer:    "folderstructure",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenRefresh := jwt.NewWithClaims(jwt.SigningMethodHS256, claimsRefresh)

	signedToken, err := token.SignedString(i.secret)
	signedTokenRefresh, err := tokenRefresh.SignedString(i.secret)

	return signedToken, signedTokenRefresh, expiresAt, err
}

func (i *TokenIssuer) Verify(rawToken string) (AuthenticatedUser, error) {
	claims := &accessClaims{}
	token, err := jwt.ParseWithClaims(
		rawToken,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("unexpected JWT signing method")
			}
			return i.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer("folderstructure"),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)
	if err != nil {
		return AuthenticatedUser{}, err
	}
	if !token.Valid {
		return AuthenticatedUser{}, errors.New("invalid JWT")
	}

	userID, err := uuid.Parse(claims.Subject)
	if claims.ExpiresAt.Time.Before(time.Now()) {
		return AuthenticatedUser{}, fmt.Errorf("token expired")
	}

	if err != nil {
		return AuthenticatedUser{}, errors.New("invalid JWT subject")
	}
	if claims.Role != "user" && claims.Role != "admin" {
		return AuthenticatedUser{}, errors.New("invalid JWT role")
	}

	return AuthenticatedUser{ID: userID, Role: claims.Role}, nil
}
