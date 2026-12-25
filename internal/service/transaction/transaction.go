package transaction

import (
	"context"
	"errors"
	"folderstructure/internal/constant/entity"
	"folderstructure/internal/service"
	"folderstructure/internal/storage"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidTransaction          = errors.New("invalid transaction")
	ErrInvalidTransactionList      = errors.New("invalid transaction list options")
	ErrInvalidTransactionDateRange = errors.New("invalid transaction date range")
)

type transactionService struct {
	repository storage.TransactionInterface
}

var _ service.Transaction = (*transactionService)(nil)

func NewTransactionService(repository storage.TransactionInterface) service.Transaction {
	return &transactionService{
		repository: repository,
	}
}

func (s *transactionService) Create(ctx context.Context, userID uuid.UUID, transaction *entity.Transaction) (*entity.Transaction, error) {
	if transaction == nil || userID == uuid.Nil {
		return nil, ErrInvalidTransaction
	}

	title := strings.TrimSpace(transaction.Title)
	description := strings.TrimSpace(transaction.Description)
	transactionType := strings.ToLower(
		strings.TrimSpace(transaction.Type),
	)

	if title == "" || len(title) > 255 {
		return nil, errors.New("invalid title")
	}

	if transaction.CategoryID == uuid.Nil {
		return nil, errors.New("invalid categoryid")
	}

	if !transaction.Amount.IsPositive() {
		return nil, errors.New("invalid amount")
	}

	if transactionType != "income" &&
		transactionType != "expense" {
		return nil, errors.New("invalid transaction type")
	}

	if transaction.TransactionDate.IsZero() {
		return nil, errors.New("invalid transaction date")
	}

	newTransaction := *transaction

	newTransaction.UserID = userID
	newTransaction.Title = title
	newTransaction.Description = description
	newTransaction.Type = transactionType

	created, err := s.repository.Create(ctx, &newTransaction)
	if err != nil {
		return nil, err
	}

	return created, nil

}

func (s *transactionService) GetAll(ctx context.Context, userID uuid.UUID) ([]entity.Transaction, error) {
	if userID == uuid.Nil {
		return nil, ErrInvalidTransaction
	}

	transactions, err := s.repository.GetAll(ctx, userID)

	if err != nil {
		return nil, err
	}

	return transactions, nil
}

func (s *transactionService) GetByID(ctx context.Context, userID uuid.UUID, transactionID uuid.UUID) (*entity.Transaction, error) {
	if userID == uuid.Nil || transactionID == uuid.Nil {
		return nil, errors.New("invalid payload")
	}

	transaction, err := s.repository.GetByID(ctx, transactionID, userID)

	if err != nil {
		return nil, err
	}

	return transaction, nil
}

func (s *transactionService) Update(ctx context.Context, userID uuid.UUID, transactionID uuid.UUID, transaction *entity.Transaction) (*entity.Transaction, error) {
	if userID == uuid.Nil || transactionID == uuid.Nil || transaction == nil {
		return nil, ErrInvalidTransaction
	}

	title := strings.TrimSpace(transaction.Title)
	description := strings.TrimSpace(transaction.Description)
	transactiontype := strings.ToLower(
		strings.TrimSpace(transaction.Type),
	)

	if title == "" || len(title) > 255 {
		return nil, errors.New("invalid title")
	}

	if transaction.CategoryID == uuid.Nil {
		return nil, errors.New("invalid categoryid")
	}

	if !transaction.Amount.IsPositive() {
		return nil, errors.New("invalid amount")
	}

	if transactiontype != "income" &&
		transactiontype != "expense" {
		return nil, errors.New("invalid transaction type")
	}

	if transaction.TransactionDate.IsZero() {
		return nil, errors.New("invalid transaction date")
	}

	updatedTransaction := *transaction

	updatedTransaction.ID = transactionID
	updatedTransaction.UserID = userID
	updatedTransaction.Title = title
	updatedTransaction.Description = description
	updatedTransaction.Type = transactiontype

	updated, err := s.repository.Update(ctx, &updatedTransaction)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *transactionService) Filter(ctx context.Context, userID uuid.UUID, options service.TransactionListOptions) ([]entity.Transaction, int64, error) {
	if userID == uuid.Nil {
		return nil, 0, ErrInvalidTransaction
	}

	// Validate pagination.
	if options.Page < 1 || options.Limit < 1 || options.Limit > 100 {
		return nil, 0, ErrInvalidTransactionList
	}

	// Validate date range.
	if options.StartDate != nil &&
		options.EndDate != nil &&
		options.StartDate.After(*options.EndDate) {
		return nil, 0, ErrInvalidTransactionList
	}

	// Validate category ID.
	if options.CategoryID != nil &&
		*options.CategoryID == uuid.Nil {
		return nil, 0, ErrInvalidTransactionList
	}

	// Normalize and validate transaction type.
	transactionType := strings.ToLower(strings.TrimSpace(options.Type))

	if transactionType != "" &&
		transactionType != "income" &&
		transactionType != "expense" {
		return nil, 0, ErrInvalidTransactionList
	}

	// Set default sorting.
	sortBy := strings.ToLower(strings.TrimSpace(options.Sort))
	sortOrder := strings.ToLower(strings.TrimSpace(options.Order))

	if sortBy == "" {
		sortBy = "transaction_date"
	}

	if sortOrder == "" {
		sortOrder = "desc"
	}

	// Validate sorting fields.
	switch sortBy {
	case "transaction_date", "amount", "created_at":
	default:
		return nil, 0, ErrInvalidTransactionList
	}

	switch sortOrder {
	case "asc", "desc":
	default:
		return nil, 0, ErrInvalidTransactionList
	}

	// Calculate pagination offset.
	offset := (int64(options.Page) - 1) * int64(options.Limit)

	if offset > int64(1<<31-1) {
		return nil, 0, ErrInvalidTransactionList
	}

	// Build storage filter.
	filter := storage.TransactionFilter{
		StartDate:  options.StartDate,
		EndDate:    options.EndDate,
		CategoryID: options.CategoryID,
		Type:       transactionType,
		SortBy:     sortBy,
		SortOrder:  sortOrder,
		PageSize:   options.Limit,
		PageOffset: int32(offset),
	}

	// Execute storage query.
	transactions, total, err := s.repository.Filter(
		ctx,
		userID,
		filter,
	)
	if err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

func (s *transactionService) GetSummary(ctx context.Context, userID uuid.UUID, startDate, endDate time.Time) (*entity.TransactionSummary, error) {

	if userID == uuid.Nil {
		return nil, ErrInvalidTransaction
	}

	if startDate.IsZero() || endDate.IsZero() || startDate.After(endDate) {
		return nil, ErrInvalidTransactionDateRange
	}

	summary, err := s.repository.GetSummary(
		ctx, userID, startDate, endDate,
	)

	if err != nil {
		return nil, err
	}

	return summary, nil
}

func (s *transactionService) GetDailySummary(ctx context.Context, userID uuid.UUID, startDate, endDate time.Time) ([]entity.DailyTransactionSummary, error) {
	if userID == uuid.Nil {
		return nil, ErrInvalidTransaction
	}
	if startDate.IsZero() || endDate.IsZero() || startDate.After(endDate) {
		return nil, ErrInvalidTransactionDateRange
	}

	summaries, err := s.repository.GetDailySummary(
		ctx, userID, startDate, endDate,
	)

	if err != nil {
		return nil, err
	}

	return summaries, nil
}
