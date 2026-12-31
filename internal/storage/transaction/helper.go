package transaction

import (
	"folderstructure/internal/constant/entity"
	"folderstructure/internal/constant/model/db"
)

func toEntity(row db.Transaction) *entity.Transaction {
	return &entity.Transaction{
		ID:              row.ID,
		UserID:          row.UserID,
		CategoryID:      row.CategoryID,
		Title:           row.Title,
		Description:     row.Description,
		Amount:          row.Amount,
		Type:            row.Type,
		TransactionDate: row.TransactionDate,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}
