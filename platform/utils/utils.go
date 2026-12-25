package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrNoSecrets    = errors.New("auth: at least one jwt secret is required")
	ErrInvalidToken = errors.New("auth: invalid or expired token")
)

type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

type Principal struct {
	ID   uuid.UUID
	Role string
}

type Manager struct {
	issuer    string
	accessTTL time.Duration
	secrets   []string
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

func ComparePassword(passwordHash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password))
}

func GenerateRefreshToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

func HashRefreshToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func NewManager(issuer string, accessTTL time.Duration, secrets []string) (*Manager, error) {
	if strings.TrimSpace(issuer) == "" {
		return nil, errors.New("auth: jwt issuer is required")
	}
	if accessTTL <= 0 {
		return nil, errors.New("auth: jwt access lifetime must be positive")
	}
	if len(secrets) == 0 {
		return nil, ErrNoSecrets
	}

	keys := make([]string, len(secrets))
	for i, secret := range secrets {
		if len(secret) < 32 {
			return nil, fmt.Errorf("auth: jwt secret at index %d must be at least 32 bytes", i)
		}
		keys[i] = secret
	}
	return &Manager{
		issuer:    issuer,
		accessTTL: accessTTL,
		secrets:   keys,
	}, nil
}

func (m *Manager) IssueAccessToken(userID uuid.UUID, role string) (string, time.Time, error) {
	if userID == uuid.Nil || !validRole(role) {
		return "", time.Time{}, errors.New("auth: valid user ID and role are required")
	}

	now := time.Now().UTC()
	expiresAt := now.Add(m.accessTTL)
	claims := Claims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(m.secrets[0]))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("auth: sign access token: %w", err)
	}
	return signed, expiresAt, nil
}

func (m *Manager) VerifyAccessToken(tokenString string) (Principal, error) {
	for _, secret := range m.secrets {
		claims := &Claims{}
		token, err := jwt.ParseWithClaims(
			tokenString,
			claims,
			func(token *jwt.Token) (any, error) {
				if token.Method != jwt.SigningMethodHS256 {
					return nil, errors.New("auth: unexpected jwt signing method")
				}
				return []byte(secret), nil
			},
			jwt.WithIssuer(m.issuer),
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			jwt.WithExpirationRequired(),
			jwt.WithIssuedAt(),
		)
		if err != nil || token == nil || !token.Valid {
			continue
		}

		userID, err := uuid.Parse(claims.Subject)
		if err != nil || userID == uuid.Nil || !validRole(claims.Role) {
			return Principal{}, ErrInvalidToken
		}
		return Principal{ID: userID, Role: claims.Role}, nil
	}

	return Principal{}, ErrInvalidToken
}

func validRole(role string) bool {
	return role == "user" || role == "admin"
}
