package category

import (
	"folderstructure/internal/constant/entity"
	"folderstructure/internal/constant/model/db"
	"time"
)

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
