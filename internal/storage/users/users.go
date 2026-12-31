package users

import (
	"context"
	"errors"

	"folderstructure/internal/constant/entity"
	"folderstructure/internal/constant/model/db"
	"folderstructure/internal/constant/model/persistencedb"
	"folderstructure/internal/storage"
	apperrors "folderstructure/internal/constant/errors"

	"github.com/google/uuid"
	"github.com/jackc/pgconn"
	"github.com/jackc/pgx/v4"
)

type repository struct {
	persistence persistencedb.PersistenceDB
}

func NewUserStorageImplement(persistence persistencedb.PersistenceDB) storage.UserInterface {
	return &repository{persistence: persistence}
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (r *repository) Create(
	ctx context.Context, user *entity.User,
) (*entity.User, error) {
	if user == nil {
		return nil, errors.New("user is required")
	}

	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}

	row, err := r.persistence.CreateUser(ctx, db.CreateUserParams{
		ID:           user.ID,
		Name:         user.Name,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		Role:         user.Role,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, apperrors.ErrUserExists
		}
		return nil, err
	}

	return &entity.User{
		ID:        row.ID,
		Name:      row.Name,
		Email:     row.Email,
		Role:      row.Role,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
		DeletedAt: row.DeletedAt,
	}, nil
}

func (r *repository) GetAll(
	ctx context.Context,
	role, search, sort, order string,
	limit, offset int32,
) ([]entity.User, int64, error) {
	total, err := r.persistence.CountUsers(ctx, db.CountUsersParams{
		Role:   role,
		Search: search,
	})
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.persistence.ListUsers(ctx, db.ListUsersParams{
		Role:       role,
		Search:     search,
		SortBy:     sort,
		SortOrder:  order,
		PageLimit:  limit,
		PageOffset: offset,
	})
	if err != nil {
		return nil, 0, err
	}

	users := make([]entity.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, entity.User{
			ID:        row.ID,
			Name:      row.Name,
			Email:     row.Email,
			Role:      row.Role,
			CreatedAt: row.CreatedAt,
			UpdatedAt: row.UpdatedAt,
			DeletedAt: row.DeletedAt,
		})
	}

	return users, total, nil
}

func (r *repository) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (*entity.User, error) {
	row, err := r.persistence.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrUserNotFound
		}
		return nil, err
	}

	return &entity.User{
		ID:        row.ID,
		Name:      row.Name,
		Email:     row.Email,
		Role:      row.Role,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
		DeletedAt: row.DeletedAt,
	}, nil
}

func (r *repository) GetByEmail(
	ctx context.Context,
	email string,
) (*entity.User, error) {
	row, err := r.persistence.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrUserNotFound
		}
		return nil, err
	}

	return &entity.User{
		ID:           row.ID,
		Name:         row.Name,
		Email:        row.Email,
		PasswordHash: row.PasswordHash,
		Role:         row.Role,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
		DeletedAt:    row.DeletedAt,
	}, nil
}

func (r *repository) Update(
	ctx context.Context, user *entity.User,
) (*entity.User, error) {
	if user == nil {
		return nil, errors.New("user is required")
	}

	row, err := r.persistence.UpdateUser(ctx, db.UpdateUserParams{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Role:  user.Role,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrUserNotFound
		}
		if isUniqueViolation(err) {
			return nil, apperrors.ErrUserExists
		}
		return nil, err
	}

	return &entity.User{
		ID:        row.ID,
		Name:      row.Name,
		Email:     row.Email,
		Role:      row.Role,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
		DeletedAt: row.DeletedAt,
	}, nil
}

func (r *repository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	rowsAffected, err := r.persistence.SoftDeleteUser(ctx, id)
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return apperrors.ErrUserNotFound
	}
	return nil
}

func (r *repository) EmailExists(
	ctx context.Context,
	email string,
) (bool, error) {
	return r.persistence.EmailExists(ctx, email)
}
