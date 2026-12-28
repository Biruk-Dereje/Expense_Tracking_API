package categories

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"folderstructure/internal/constant/entity"
	"folderstructure/internal/constant/model/db"
	"folderstructure/internal/constant/model/persistencedb"
	"folderstructure/internal/storage"

	"github.com/jackc/pgconn"
	"github.com/jackc/pgx/v4"
)

type repository struct {
	persistence persistencedb.PersistenceDB
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == "categories_user_name_active_unique"
}

func NewCategoryStorageImplement(
	persistence persistencedb.PersistenceDB,
) storage.CategoryInterface {
	return &repository{
		persistence: persistence,
	}
}
func toEntity(row db.Category) *entity.Category {
	var deletedAt *time.Time

	if row.DeletedAt.Valid {
		deletedAt = &row.DeletedAt.Time
	}

	return &entity.Category{
		ID:          row.ID,
		UserID:      row.UserID,
		Name:        row.Name,
		Description: row.Description,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   deletedAt,
	}
}

func (r *repository) Create(ctx context.Context, category *entity.Category) (*entity.Category, error) {
	if category == nil {
		return nil, errors.New("category is required")
	}

	row, err := r.persistence.CreateCategory(
		ctx,
		db.CreateCategoryParams{
			UserID:      category.UserID,
			Name:        category.Name,
			Description: category.Description,
		},
	)

	if err != nil {
		if isUniqueViolation(err) {
			return nil, storage.ErrCategoryExists
		}
		return nil, err
	}

	return toEntity(row), nil
}

func (r *repository) GetAll(ctx context.Context, userID uuid.UUID) ([]entity.Category, error) {
	rows, err := r.persistence.GetAllCategories(ctx, userID)

	if err != nil {
		return nil, err
	}

	categories := make([]entity.Category, 0, len(rows))

	for _, row := range rows {
		categories = append(categories, *toEntity(row))
	}

	return categories, nil
}

func (r *repository) GetByID(ctx context.Context, id, userID uuid.UUID) (*entity.Category, error) {
	row, err := r.persistence.GetCategoryByID(ctx, db.GetCategoryByIDParams{
		ID:     id,
		UserID: userID,
	},
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, storage.ErrCategoryNotFound
		}
		return nil, err
	}
	return toEntity(row), nil
}

func (r *repository) Update(ctx context.Context, category *entity.Category) (*entity.Category, error) {
	if category == nil {
		return nil, errors.New("category is required")
	}

	row, err := r.persistence.UpdateCategory(ctx, db.UpdateCategoryParams{
		ID:          category.ID,
		UserID:      category.UserID,
		Name:        category.Name,
		Description: category.Description,
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, storage.ErrCategoryNotFound
		}
		if isUniqueViolation(err) {
			return nil, storage.ErrCategoryExists
		}
		return nil, err
	}

	return toEntity(row), nil
}

func (r *repository) SoftDelete(ctx context.Context, id, userID uuid.UUID) error {
	rowsAffected, err := r.persistence.DeleteCategory(ctx, db.DeleteCategoryParams{
		ID:     id,
		UserID: userID,
	})

	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return storage.ErrCategoryNotFound
	}
	return nil
}
