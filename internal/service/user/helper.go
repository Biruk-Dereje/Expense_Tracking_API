package user

import (
	"fmt"
	"folderstructure/internal/constant/entity"
	"net/mail"
	"strings"
	"unicode/utf8"
)

func normalizeProfile(name, email string) (string, string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 255 {
		return "", "", fmt.Errorf("%w: name must contain 1 to 255 characters", ErrInvalidUser)
	}

	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return "", "", fmt.Errorf("%w: valid email is required", ErrInvalidUser)
	}

	return name, email, nil
}

func validatePassword(password string) error {
	if len(password) < 8 || len(password) > maxBcryptPasswordBytes {
		return fmt.Errorf("%w: password must be 8 to 72 bytes", ErrInvalidUser)
	}
	return nil
}

func publicUser(user *entity.User) *entity.User {
	if user == nil {
		return nil
	}

	result := *user
	result.PasswordHash = ""
	return &result
}
