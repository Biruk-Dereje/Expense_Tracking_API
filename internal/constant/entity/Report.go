package entity

import (
	"time"

	"github.com/google/uuid"
)

type ReportStatus string

const (
	ReportPending    ReportStatus = "pending"
	ReportProcessing ReportStatus = "processing"
	ReportCompleted  ReportStatus = "completed"
	ReportFailed     ReportStatus = "failed"
)

type FinancialReportJob struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	StartDate time.Time
	EndDate   time.Time
	Status    ReportStatus
	CreatedAt time.Time
	UpdatedAt time.Time
	Error     string
	Result    *FinancialReport
}

type FinancialReport struct {
	Summary     TransactionSummary
	Daily       []DailyTransactionSummary
	GeneratedAt time.Time
}
