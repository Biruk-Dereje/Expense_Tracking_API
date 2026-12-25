package transaction

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	transactionrequest "folderstructure/internal/constant/dto/transaction/request"
	transactionresponse "folderstructure/internal/constant/dto/transaction/response"
	"folderstructure/internal/constant/entity"
	"folderstructure/internal/handler"
	authmiddleware "folderstructure/internal/handler/middleware"
	"folderstructure/internal/service"
	transactionservice "folderstructure/internal/service/transaction"
	"folderstructure/internal/storage"
	"folderstructure/platform/logger"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type TransactionHandler struct {
	log     logger.Logger
	service service.Transaction
}

var _ handler.TransactionHandler = (*TransactionHandler)(nil)

func NewTransactionHandler(log logger.Logger, transactionService service.Transaction,
) *TransactionHandler {
	return &TransactionHandler{
		log:     log,
		service: transactionService,
	}
}

func (h *TransactionHandler) Create(w http.ResponseWriter, r *http.Request) {
	principal, ok := authmiddleware.AuthenticatedUserFromContext(r.Context())

	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
	}

	defer r.Body.Close()

	var req transactionrequest.CreateTransactionRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request payload",
		})
		return
	}

	amount, transactionDate, err := parseAmountAndDate(
		req.Amount,
		req.TransactionDate,
	)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	created, err := h.service.Create(
		r.Context(),
		principal.ID,
		&entity.Transaction{
			CategoryID:      req.CategoryID,
			Title:           req.Title,
			Description:     req.Description,
			Amount:          amount,
			Type:            req.Type,
			TransactionDate: transactionDate,
		})

	if err != nil {
		switch {
		case errors.Is(err, transactionservice.ErrInvalidTransaction):
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})
		case errors.Is(err, storage.ErrCategoryNotFound):
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "internal server error",
			})
		default:
			h.log.Error(r.Context(), "Failed to create transaction", zap.Error(err))
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "internal server error",
			})
		}
		return
	}
	writeJSON(w, http.StatusCreated, toTransactionResponse(created))
}

// GetAll retrieves all transactions belonging to the authenticated user.
func (h *TransactionHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	principal, ok := authmiddleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	transactions, err := h.service.GetAll(r.Context(), principal.ID)
	if err != nil {
		h.log.Error(r.Context(), "Failed to retrieve transactions", zap.Error(err))
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
		return
	}

	responses := make(
		[]transactionresponse.TransactionResponse,
		0,
		len(transactions),
	)

	for i := range transactions {
		responses = append(
			responses,
			toTransactionResponse(&transactions[i]),
		)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": responses,
	})
}

// GetByID retrieves one transaction belonging to the authenticated user.
func (h *TransactionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	principal, ok := authmiddleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	transactionID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid transaction ID",
		})
		return
	}

	transaction, err := h.service.GetByID(
		r.Context(),
		principal.ID,
		transactionID,
	)
	if err != nil {
		switch {
		case errors.Is(err, transactionservice.ErrInvalidTransaction):
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})

		case errors.Is(err, storage.ErrTransactionNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "transaction not found",
			})

		default:
			h.log.Error(r.Context(), "Failed to retrieve transaction", zap.Error(err))
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "internal server error",
			})
		}
		return
	}

	writeJSON(w, http.StatusOK, toTransactionResponse(transaction))
}

// Update modifies an existing transaction.
func (h *TransactionHandler) Update(w http.ResponseWriter, r *http.Request) {
	principal, ok := authmiddleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	transactionID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid transaction ID",
		})
		return
	}

	defer r.Body.Close()

	var req transactionrequest.UpdateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request payload",
		})
		return
	}

	amount, transactionDate, err := parseAmountAndDate(
		req.Amount,
		req.TransactionDate,
	)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	updated, err := h.service.Update(
		r.Context(),
		principal.ID,
		transactionID,
		&entity.Transaction{
			CategoryID:      req.CategoryID,
			Title:           req.Title,
			Description:     req.Description,
			Amount:          amount,
			Type:            req.Type,
			TransactionDate: transactionDate,
		},
	)
	if err != nil {
		switch {
		case errors.Is(err, transactionservice.ErrInvalidTransaction):
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})

		case errors.Is(err, storage.ErrTransactionNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "transaction not found or category unavailable",
			})

		default:
			h.log.Error(r.Context(), "Failed to update transaction", zap.Error(err))
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "internal server error",
			})
		}
		return
	}

	writeJSON(w, http.StatusOK, toTransactionResponse(updated))
}

// Filter retrieves transactions using optional filters and pagination.
func (h *TransactionHandler) Filter(w http.ResponseWriter, r *http.Request) {
	principal, ok := authmiddleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	options, err := parseTransactionListRequest(r.URL.Query())
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	transactions, total, err := h.service.Filter(
		r.Context(),
		principal.ID,
		options,
	)
	if err != nil {
		switch {
		case errors.Is(err, transactionservice.ErrInvalidTransaction),
			errors.Is(err, transactionservice.ErrInvalidTransactionList),
			errors.Is(err, transactionservice.ErrInvalidTransactionDateRange):

			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})

		default:
			h.log.Error(r.Context(), "Failed to filter transactions", zap.Error(err))
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "internal server error",
			})
		}
		return
	}

	responses := make(
		[]transactionresponse.TransactionResponse,
		0,
		len(transactions),
	)

	for i := range transactions {
		responses = append(
			responses,
			toTransactionResponse(&transactions[i]),
		)
	}

	totalPages := (total + int64(options.Limit) - 1) / int64(options.Limit)

	writeJSON(w, http.StatusOK, transactionresponse.TransactionListResponse{
		Data: responses,
		Pagination: transactionresponse.PaginationResponse{
			Page:       options.Page,
			Limit:      options.Limit,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

// GetSummary retrieves total income, expenses and balance.
func (h *TransactionHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	principal, ok := authmiddleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	startDate, endDate, err := parseDateRange(r.URL.Query())
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	summary, err := h.service.GetSummary(
		r.Context(),
		principal.ID,
		startDate,
		endDate,
	)
	if err != nil {
		switch {
		case errors.Is(err, transactionservice.ErrInvalidTransaction),
			errors.Is(err, transactionservice.ErrInvalidTransactionDateRange):

			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})

		default:
			h.log.Error(r.Context(), "Failed to retrieve transaction summary", zap.Error(err))
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "internal server error",
			})
		}
		return
	}

	writeJSON(w, http.StatusOK, transactionresponse.TransactionSummaryResponse{
		TotalIncome:  summary.TotalIncome.String(),
		TotalExpense: summary.TotalExpense.String(),
		Balance:      summary.Balance.String(),
	})
}

// GetDailySummary retrieves daily income and expense totals.
func (h *TransactionHandler) GetDailySummary(w http.ResponseWriter, r *http.Request) {
	principal, ok := authmiddleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	startDate, endDate, err := parseDateRange(r.URL.Query())
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	summaries, err := h.service.GetDailySummary(
		r.Context(),
		principal.ID,
		startDate,
		endDate,
	)
	if err != nil {
		switch {
		case errors.Is(err, transactionservice.ErrInvalidTransaction),
			errors.Is(err, transactionservice.ErrInvalidTransactionDateRange):

			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})

		default:
			h.log.Error(r.Context(), "Failed to retrieve daily transaction summary", zap.Error(err))
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "internal server error",
			})
		}
		return
	}

	responses := make(
		[]transactionresponse.DailyTransactionSummaryResponse,
		0,
		len(summaries),
	)

	for _, summary := range summaries {
		responses = append(responses, transactionresponse.DailyTransactionSummaryResponse{
			TransactionDate: summary.TransactionDate.Format("2006-01-02"),
			Type:            summary.Type,
			TotalAmount:     summary.TotalAmount.String(),
		})
	}

	writeJSON(w, http.StatusOK, transactionresponse.DailySummaryResponse{
		Data: responses,
	})
}

// parseAmountAndDate converts the HTTP amount and date into application types.
func parseAmountAndDate(
	amountValue string,
	dateValue string,
) (decimal.Decimal, time.Time, error) {
	amount, err := decimal.NewFromString(strings.TrimSpace(amountValue))
	if err != nil || !amount.IsPositive() {
		return decimal.Zero, time.Time{}, errors.New("amount must be a positive decimal number")
	}

	transactionDate, err := time.Parse("2006-01-02", strings.TrimSpace(dateValue))
	if err != nil {
		return decimal.Zero, time.Time{}, errors.New("transaction_date must use YYYY-MM-DD format")
	}

	return amount, transactionDate, nil
}

// parseTransactionListRequest converts URL query parameters into service options.
func parseTransactionListRequest(
	query url.Values,
) (service.TransactionListOptions, error) {
	parsePositiveInt32 := func(key string, defaultValue int32) (int32, error) {
		value := query.Get(key)
		if value == "" {
			return defaultValue, nil
		}

		parsed, err := strconv.ParseInt(value, 10, 32)
		if err != nil || parsed < 1 {
			return 0, errors.New(key + " must be a positive number")
		}

		return int32(parsed), nil
	}

	page, err := parsePositiveInt32("page", 1)
	if err != nil {
		return service.TransactionListOptions{}, err
	}

	limit, err := parsePositiveInt32("limit", 20)
	if err != nil {
		return service.TransactionListOptions{}, err
	}

	if limit > 100 {
		return service.TransactionListOptions{}, errors.New("limit cannot be greater than 100")
	}

	if (int64(page)-1)*int64(limit) > int64(1<<31-1) {
		return service.TransactionListOptions{}, errors.New("page is too large")
	}

	startDate, err := parseOptionalDate(query.Get("start_date"))
	if err != nil {
		return service.TransactionListOptions{}, err
	}

	endDate, err := parseOptionalDate(query.Get("end_date"))
	if err != nil {
		return service.TransactionListOptions{}, err
	}

	if startDate != nil && endDate != nil && startDate.After(*endDate) {
		return service.TransactionListOptions{}, errors.New("start_date must not be after end_date")
	}

	var categoryID *uuid.UUID
	if value := strings.TrimSpace(query.Get("category_id")); value != "" {
		id, err := uuid.Parse(value)
		if err != nil || id == uuid.Nil {
			return service.TransactionListOptions{}, errors.New("invalid category_id")
		}
		categoryID = &id
	}

	transactionType := strings.ToLower(strings.TrimSpace(query.Get("type")))
	if transactionType != "" &&
		transactionType != "income" &&
		transactionType != "expense" {
		return service.TransactionListOptions{}, errors.New("type must be income or expense")
	}

	sort := strings.ToLower(strings.TrimSpace(query.Get("sort")))
	if sort == "" {
		sort = "transaction_date"
	}

	order := strings.ToLower(strings.TrimSpace(query.Get("order")))
	if order == "" {
		order = "desc"
	}

	return service.TransactionListOptions{
		Page:       page,
		Limit:      limit,
		StartDate:  startDate,
		EndDate:    endDate,
		CategoryID: categoryID,
		Type:       transactionType,
		Sort:       sort,
		Order:      order,
	}, nil
}

//parse optionalDate parses an optional yyy-mmm-ddd date

func parseOptionalDate(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return nil, nil
	}

	parsed, err := time.Parse("2006-01-02", value)

	if err != nil {
		return nil, errors.New("date must use YYYY-MM-DD format")
	}

	return &parsed, nil
}

// parseDateRange requires both start_date and end_date.
func parseDateRange(query url.Values) (time.Time, time.Time, error) {
	startDate, err := parseOptionalDate(query.Get("start_date"))
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	endDate, err := parseOptionalDate(query.Get("end_date"))
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	if startDate == nil || endDate == nil {
		return time.Time{}, time.Time{}, errors.New("start_date and end_date are required")
	}

	if startDate.After(*endDate) {
		return time.Time{}, time.Time{}, errors.New("start_date must not be after end_date")
	}

	return *startDate, *endDate, nil
}

// toTransactionResponse converts an entity into an HTTP response.
func toTransactionResponse(
	transaction *entity.Transaction,
) transactionresponse.TransactionResponse {
	return transactionresponse.TransactionResponse{
		ID:              transaction.ID,
		CategoryID:      transaction.CategoryID,
		Title:           transaction.Title,
		Description:     transaction.Description,
		Amount:          transaction.Amount.String(),
		Type:            transaction.Type,
		TransactionDate: transaction.TransactionDate.Format("2006-01-02"),
		CreatedAt:       transaction.CreatedAt,
		UpdatedAt:       transaction.UpdatedAt,
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
