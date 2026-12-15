package user

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"folderstructure/internal/constant/entity"
	"folderstructure/internal/service"
	"folderstructure/internal/storage"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidUser        = errors.New("invalid user")
	ErrEmailAlreadyUsed   = errors.New("email is already registered")
	ErrInvalidCredentials = errors.New("Invalid Credentials")
)

const maxBcryptPasswordBytes = 72

type userService struct {
	repository storage.UserInterface
}

func NewUserService(repository storage.UserInterface) service.User {
	return &userService{repository: repository}
}

func (s *userService) Register(ctx context.Context, name, email, password string) (*entity.User, error) {
	name, email, err := normalizeProfile(name, email)
	if err != nil {
		return nil, err
	}
	if err := validatePassword(password); err != nil {
		return nil, err
	}

	exists, err := s.repository.EmailExists(ctx, email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrEmailAlreadyUsed
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	created, err := s.repository.Create(ctx, &entity.User{
		Name:         name,
		Email:        email,
		PasswordHash: string(passwordHash),
		Role:         "user",
	})
	if errors.Is(err, storage.ErrUserExists) {
		// The unique database index protects against simultaneous registrations.
		return nil, ErrEmailAlreadyUsed
	}
	if err != nil {
		return nil, err
	}

	return publicUser(created), nil
}

func (s *userService) Login(ctx context.Context,email string,password string,) (*entity.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		return nil, ErrInvalidCredentials
	}

	user, err := s.repository.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	user.PasswordHash = ""
	return user, nil
}

func (s *userService) GetAll(ctx context.Context) ([]entity.User, error) {
	users, err := s.repository.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	for i := range users {
		users[i].PasswordHash = ""
	}
	return users, nil
}

func (s *userService) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	// key := "user:" +id.String()

	// if val, err := s.reds.get
	user, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return publicUser(user), nil
}

func (s *userService) UpdateProfile(
	ctx context.Context,
	id uuid.UUID,
	name, email string,
) (*entity.User, error) {
	name, email, err := normalizeProfile(name, email)
	if err != nil {
		return nil, err
	}

	current, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	existing, err := s.repository.GetByEmail(ctx, email)
	if err == nil && existing.ID != id {
		return nil, ErrEmailAlreadyUsed
	}
	if err != nil && !errors.Is(err, storage.ErrUserNotFound) {
		return nil, err
	}

	updated, err := s.repository.Update(ctx, &entity.User{
		ID:    id,
		Name:  name,
		Email: email,
		Role:  current.Role,
	})
	if errors.Is(err, storage.ErrUserExists) {
		return nil, ErrEmailAlreadyUsed
	}
	if err != nil {
		return nil, err
	}

	return publicUser(updated), nil
}

func (s *userService) SoftDelete(ctx context.Context,id uuid.UUID,) error {
	return s.repository.SoftDelete(ctx, id)
}
