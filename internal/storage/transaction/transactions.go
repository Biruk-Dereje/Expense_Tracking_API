package transaction

import (
	"context"
	"database/sql"
	"errors"
	"folderstructure/internal/constant/entity"
	"folderstructure/internal/constant/model/db"
	"folderstructure/internal/constant/model/persistencedb"
	"folderstructure/internal/storage"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/jackc/pgx/v4"
)

type repository struct {
	persistence persistencedb.PersistenceDB
}

func NewTransactionStorageImplement(
	persistence persistencedb.PersistenceDB,
) storage.TransactionInterface {
	return &repository{
		persistence: persistence,
	}
}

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

func (r *repository) Create(ctx context.Context, transaction *entity.Transaction) (*entity.Transaction, error) {
	if transaction == nil {
		return nil, errors.New("transaction is required")
	}

	row, err := r.persistence.CreateTransaction(
		ctx,
		db.CreateTransactionParams{
			UserID:          transaction.UserID,
			CategoryID:      transaction.CategoryID,
			Title:           transaction.Title,
			Description:     transaction.Description,
			Amount:          transaction.Amount,
			TransactionType: transaction.Type,
			TransactionDate: transaction.TransactionDate,
		},
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, storage.ErrTransactionNotFound
		}

		return nil, err
	}
	return toEntity(row), nil
}

func (r *repository) GetAll(ctx context.Context, userID uuid.UUID) ([]entity.Transaction, error) {
	rows, err := r.persistence.GetAllTransactions(ctx, userID)

	if err != nil {
		return nil, err
	}

	transactions := make([]entity.Transaction, 0, len(rows))

	for _, row := range rows {
		transactions = append(transactions, *toEntity(row))
	}

	return transactions, nil
}

func (r *repository) GetByID(ctx context.Context, id, userID uuid.UUID) (*entity.Transaction, error) {
	row, err := r.persistence.GetTransactionByID(ctx, db.GetTransactionByIDParams{
		ID:     id,
		UserID: userID,
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, storage.ErrTransactionNotFound
		}
	}
	return toEntity(row), nil
}

func (r *repository) Update(ctx context.Context, transaction *entity.Transaction) (*entity.Transaction, error) {
	if transaction == nil {
		return nil, errors.New("transaction is required")
	}

	row, err := r.persistence.UpdateTransaction(ctx, db.UpdateTransactionParams{
		ID:              transaction.ID,
		UserID:          transaction.ID,
		CategoryID:      transaction.CategoryID,
		Title:           transaction.Title,
		Description:     transaction.Description,
		Amount:          transaction.Amount,
		Type:            transaction.Type,
		TransactionDate: transaction.TransactionDate,
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, storage.ErrTransactionNotFound
		}
		return nil, err
	}

	return toEntity(row), nil
}
func (r *repository) Filter(
	ctx context.Context,
	userID uuid.UUID,
	filter storage.TransactionFilter,
) ([]entity.Transaction, int64, error) {

	// Validate pagination.
	if filter.PageSize <= 0 || filter.PageOffset < 0 {
		return nil, 0, storage.ErrInvalidTransactionFilter
	}

	// Validate date range.
	if filter.StartDate != nil &&
		filter.EndDate != nil &&
		filter.StartDate.After(*filter.EndDate) {
		return nil, 0, storage.ErrInvalidTransactionFilter
	}

	// Convert optional start date.
	startDate := sql.NullTime{}
	if filter.StartDate != nil {
		startDate = sql.NullTime{
			Time:  *filter.StartDate,
			Valid: true,
		}
	}

	// Convert optional end date.
	endDate := sql.NullTime{}
	if filter.EndDate != nil {
		endDate = sql.NullTime{
			Time:  *filter.EndDate,
			Valid: true,
		}
	}

	// Convert optional category ID.
	categoryID := uuid.NullUUID{}
	if filter.CategoryID != nil {
		categoryID = uuid.NullUUID{
			UUID:  *filter.CategoryID,
			Valid: true,
		}
	}

	// Convert optional transaction type.
	transactionType := sql.NullString{}
	if filter.Type != "" {
		transactionType = sql.NullString{
			String: strings.ToLower(strings.TrimSpace(filter.Type)),
			Valid:  true,
		}

		if transactionType.String != "income" &&
			transactionType.String != "expense" {
			return nil, 0, storage.ErrInvalidTransactionFilter
		}
	}

	// Set default sorting.
	sortBy := strings.ToLower(strings.TrimSpace(filter.SortBy))
	sortOrder := strings.ToLower(strings.TrimSpace(filter.SortOrder))

	if sortBy == "" {
		sortBy = "transaction_date"
	}

	if sortOrder == "" {
		sortOrder = "desc"
	}

	// Validate sorting options.
	switch sortBy {
	case "transaction_date", "amount", "created_at":
	default:
		return nil, 0, storage.ErrInvalidTransactionFilter
	}

	switch sortOrder {
	case "asc", "desc":
	default:
		return nil, 0, storage.ErrInvalidTransactionFilter
	}

	// Count matching transactions.
	total, err := r.persistence.CountFilteredTransactions(
		ctx,
		db.CountFilteredTransactionsParams{
			UserID:          userID,
			StartDate:       startDate,
			EndDate:         endDate,
			CategoryID:      categoryID,
			TransactionType: transactionType,
		},
	)
	if err != nil {
		return nil, 0, err
	}

	// Retrieve paginated transactions.
	rows, err := r.persistence.FilterTransactions(
		ctx,
		db.FilterTransactionsParams{
			UserID:          userID,
			StartDate:       startDate,
			EndDate:         endDate,
			CategoryID:      categoryID,
			TransactionType: transactionType,
			SortBy:          sortBy,
			SortOrder:       sortOrder,
			PageSize:        filter.PageSize,
			PageOffset:      filter.PageOffset,
		},
	)
	if err != nil {
		return nil, 0, err
	}

	transactions := make([]entity.Transaction, 0, len(rows))

	for _, row := range rows {
		transactions = append(transactions, *toEntity(row))
	}

	return transactions, total, nil
}
func (r *repository) GetSummary(ctx context.Context, userID uuid.UUID, startDate, endDate time.Time) (*entity.TransactionSummary, error) {
	row, err := r.persistence.GetTransactionSummary(ctx, db.GetTransactionSummaryParams{
		UserID:    userID,
		StartDate: startDate,
		EndDate:   endDate,
	})

	if err != nil {
		return nil, err
	}

	return &entity.TransactionSummary{
		TotalIncome:  row.TotalIncome,
		TotalExpense: row.TotalExpense,
		Balance:      row.Balance,
	}, nil
}

func (r *repository) GetDailySummary(ctx context.Context, userID uuid.UUID, startDate, endDate time.Time) ([]entity.DailyTransactionSummary, error) {
	rows, err := r.persistence.GetDailyTransactionSummary(ctx, db.GetDailyTransactionSummaryParams{
		UserID:    userID,
		StartDate: startDate,
		EndDate:   endDate,
	})

	if err != nil {
		return nil, err
	}

	summaries := make([]entity.DailyTransactionSummary, 0, len(rows))

	for _, row := range rows {
		summaries = append(summaries, entity.DailyTransactionSummary{
			TransactionDate: row.TransactionDate,
			Type:            row.Type,
			TotalAmount:     row.TotalAmount,
		})
	}
	return summaries, nil
}
