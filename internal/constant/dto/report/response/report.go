package response

import (
	"time"

	"github.com/google/uuid"
)

type FinancialReportJobResponse struct {
	ID        uuid.UUID              `json:"id"`
	Status    string                 `json:"status"`
	StartDate string                 `json:"start_date"`
	EndDate   string                 `json:"end_date"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
	Error     string                 `json:"error,omitempty"`
	Result    *FinancialReportResult `json:"result,omitempty"`
}

type FinancialReportResult struct {
	Summary     FinancialSummaryResponse  `json:"summary"`
	Daily       []DailyTransactionSummary `json:"daily"`
	GeneratedAt time.Time                 `json:"generated_at"`
}

type FinancialSummaryResponse struct {
	TotalIncome  string `json:"total_income"`
	TotalExpense string `json:"total_expense"`
	Balance      string `json:"balance"`
}

type DailyTransactionSummary struct {
	TransactionDate string `json:"transaction_date"`
	Type            string `json:"type"`
	TotalAmount     string `json:"total_amount"`
}
