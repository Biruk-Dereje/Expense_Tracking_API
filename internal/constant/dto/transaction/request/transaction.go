package request

import "github.com/google/uuid"

type CreateTransactionRequest struct {
	CategoryID      uuid.UUID `json:"category_id"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	Amount          string    `json:"amount"`
	Type            string    `json:"type"`
	TransactionDate string    `json:"transaction_date"`
}

type UpdateTransactionRequest struct {
	CategoryID      uuid.UUID `json:"category_id"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	Amount          string    `json:"amount"`
	Type            string    `json:"type"`
	TransactionDate string    `json:"transaction_date"`
}
