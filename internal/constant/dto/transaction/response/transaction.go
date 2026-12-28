package response

import (
	"time"

	"github.com/google/uuid"
)

type TransactionResponse struct {
    ID              uuid.UUID `json:"id"`
    CategoryID      uuid.UUID `json:"category_id"`
    Title           string    `json:"title"`
    Description     string    `json:"description"`
    Amount          string    `json:"amount"`
    Type            string    `json:"type"`
    TransactionDate string    `json:"transaction_date"`
    CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
}

type TransactionListResponse struct {
    Data       []TransactionResponse `json:"data"`
    Pagination PaginationResponse    `json:"pagination"`
}

type PaginationResponse struct {
    Page       int32 `json:"page"`
    Limit      int32 `json:"limit"`
    Total      int64 `json:"total"`
    TotalPages int64 `json:"total_pages"`
}

type TransactionSummaryResponse struct {
    TotalIncome  string `json:"total_income"`
    TotalExpense string `json:"total_expense"`
    Balance      string `json:"balance"`
}

type DailyTransactionSummaryResponse struct {
    TransactionDate string `json:"transaction_date"`
    Type            string `json:"type"`
    TotalAmount     string `json:"total_amount"`
}

type DailySummaryResponse struct {
    Data []DailyTransactionSummaryResponse `json:"data"`
}



 