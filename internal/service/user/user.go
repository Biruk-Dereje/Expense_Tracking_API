package user

import (
	"context"
	"errors"
	"strings"
	"time"

	"folderstructure/internal/constant/entity"
	apperrors "folderstructure/internal/constant/errors"
	"folderstructure/internal/service"
	"folderstructure/internal/storage"
	"folderstructure/platform/utils"

	"github.com/google/uuid"
)

var (
	ErrInvalidUser         = errors.New("invalid user")
	ErrEmailAlreadyUsed    = errors.New("email is already registered")
	ErrInvalidCredentials  = errors.New("Invalid Credentials")
	ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")
	ErrInvalidUserList     = errors.New("invalid user list options")
)

const maxBcryptPasswordBytes = 72

type userService struct {
	repository      storage.UserInterface
	refreshSessions storage.RefreshSessionInterface
	authManager     *utils.Manager
	refreshTTL      time.Duration
}

func NewUserService(repository storage.UserInterface, refreshSession storage.RefreshSessionInterface, authManager *utils.Manager, refreshTTL time.Duration) service.User {
	return &userService{
		repository:      repository,
		refreshSessions: refreshSession,
		authManager:     authManager,
		refreshTTL:      refreshTTL,
	}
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

	passwordHash, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	created, err := s.repository.Create(ctx, &entity.User{
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         "user",
	})
	if errors.Is(err, apperrors.ErrUserExists) {
		// The unique database index protects against simultaneous registrations.
		return nil, ErrEmailAlreadyUsed
	}
	if err != nil {
		return nil, err
	}

	return publicUser(created), nil
}

func (s *userService) Login(ctx context.Context, email string, password string) (*entity.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		return nil, ErrInvalidCredentials
	}

	user, err := s.repository.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, apperrors.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	err = utils.ComparePassword(user.PasswordHash, password)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	user.PasswordHash = ""
	return user, nil
}

func (s *userService) GetAll(
	ctx context.Context,
	options entity.UserListOptions,
) ([]entity.User, int64, error) {
	if options.Page < 1 || options.Limit < 1 || options.Limit > 100 {
		return nil, 0, ErrInvalidUserList
	}
	if options.Role != "" && options.Role != "user" && options.Role != "admin" {
		return nil, 0, ErrInvalidUserList
	}
	if options.Sort != "name" && options.Sort != "email" && options.Sort != "created_at" {
		return nil, 0, ErrInvalidUserList
	}
	if options.Order != "asc" && options.Order != "desc" {
		return nil, 0, ErrInvalidUserList
	}

	offset := (int64(options.Page) - 1) * int64(options.Limit)
	if offset > int64(1<<31-1) {
		return nil, 0, ErrInvalidUserList
	}

	users, total, err := s.repository.GetAll(
		ctx,
		options.Role,
		options.Search,
		options.Sort,
		options.Order,
		options.Limit,
		int32(offset),
	)
	if err != nil {
		return nil, 0, err
	}

	for i := range users {
		users[i].PasswordHash = ""
	}
	return users, total, nil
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
	if err != nil && !errors.Is(err, apperrors.ErrUserNotFound) {
		return nil, err
	}

	updated, err := s.repository.Update(ctx, &entity.User{
		ID:    id,
		Name:  name,
		Email: email,
		Role:  current.Role,
	})
	if errors.Is(err, apperrors.ErrUserExists) {
		return nil, ErrEmailAlreadyUsed
	}
	if err != nil {
		return nil, err
	}

	return publicUser(updated), nil
}

func (s *userService) SoftDelete(ctx context.Context, id uuid.UUID) error {
	if err := s.repository.SoftDelete(ctx, id); err != nil {
		return err
	}

	// Then, revoke all refresh sessions belonging to the user.
	if err := s.refreshSessions.RevokeAll(ctx, id); err != nil {
		return err
	}

	return nil
}

func (s *userService) CreateRefreshToken(ctx context.Context, userID uuid.UUID) (string, error) {
	refreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		return "", err
	}

	tokenHash := utils.HashRefreshToken(refreshToken)
	expiresAt := time.Now().UTC().Add(s.refreshTTL)
	if err := s.refreshSessions.Create(ctx, userID, tokenHash, expiresAt); err != nil {
		return "", err
	}

	return refreshToken, nil
}

func (s *userService) Refresh(ctx context.Context, refreshToken string) (*entity.AuthTokens, error) {
	if refreshToken == "" {
		return nil, ErrInvalidRefreshToken
	}

	tokenHash := utils.HashRefreshToken(refreshToken)

	session, err := s.refreshSessions.Get(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, apperrors.ErrRefreshSessionNotFound) {
			return nil, ErrInvalidRefreshToken
		}
		return nil, err
	}
	user, err := s.repository.GetByID(ctx, session.UserID)
	if err != nil {
		return nil, err
	}

	accessToken, expiresAt, err := s.authManager.IssueAccessToken(
		user.ID,
		user.Role,
	)
	if err != nil {
		return nil, err
	}

	newRefreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	newTokenHash := utils.HashRefreshToken(newRefreshToken)
	newExpiresAt := time.Now().UTC().Add(s.refreshTTL)

	if err := s.refreshSessions.Rotate(ctx, tokenHash, user.ID, newTokenHash, newExpiresAt); err != nil {
		if errors.Is(err, apperrors.ErrRefreshSessionNotFound) {
			return nil, ErrInvalidRefreshToken
		}
		return nil, err
	}

	return &entity.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(time.Until(expiresAt).Seconds()),
	}, nil
}

func (s *userService) Logout(ctx context.Context, userID uuid.UUID, refreshToken string) error {
	if refreshToken == "" {
		return ErrInvalidRefreshToken
	}

	tokenHash := utils.HashRefreshToken(refreshToken)

	session, err := s.refreshSessions.Get(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, apperrors.ErrRefreshSessionNotFound) {
			return ErrInvalidRefreshToken
		}
		return err
	}

	if session.UserID != userID {
		return ErrInvalidRefreshToken
	}

	return s.refreshSessions.Revoke(ctx, tokenHash)
}
