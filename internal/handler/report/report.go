package report

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	reportrequest "folderstructure/internal/constant/dto/report/request"
	reportresponse "folderstructure/internal/constant/dto/report/response"
	"folderstructure/internal/constant/entity"
	apperrors "folderstructure/internal/constant/errors"
	"folderstructure/internal/handler"
	authmiddleware "folderstructure/internal/handler/middleware"
	"folderstructure/internal/service"
	"folderstructure/platform/logger"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/joomcode/errorx"
	"go.uber.org/zap"
)

type ReportHandler struct {
	log     logger.Logger
	service service.Report
}

func NewReportHandler(log logger.Logger, reportService service.Report) *ReportHandler {
	return &ReportHandler{
		log:     log,
		service: reportService,
	}
}

var _ handler.ReportHandler = (*ReportHandler)(nil)

func (h *ReportHandler) GenerateFinancialReport(w http.ResponseWriter, r *http.Request) {
	principal, ok := authmiddleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	defer r.Body.Close()

	var req reportrequest.GenerateFinancialReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	startDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.StartDate))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid start_date; use YYYY-MM-DD"})
		return
	}

	endDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.EndDate))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid end_date; use YYYY-MM-DD"})
		return
	}

	if endDate.Before(startDate) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "end_date must not be before start_date"})
		return
	}

	job, err := h.service.GenerateFinancialReport(principal.ID, startDate, endDate)
	if err != nil {
		if errorx.IsOfType(err, apperrors.ErrInvalidUserInput) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}

		h.log.Error(r.Context(), "Failed to submit financial report job", zap.Error(err))
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to generate financial report"})
		return
	}

	writeJSON(w, http.StatusAccepted, mapJobResponse(job))
}

func (h *ReportHandler) GetJob(w http.ResponseWriter, r *http.Request) {
	principal, ok := authmiddleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	jobID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid report job ID"})
		return
	}

	job, err := h.service.GetJob(jobID, principal.ID)
	if err != nil {
		if errorx.IsOfType(err, apperrors.ErrReportJobNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "report job not found"})
			return
		}

		if errorx.IsOfType(err, apperrors.ErrInvalidUserInput) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}

		h.log.Error(r.Context(), "Failed to retrieve financial report job", zap.Error(err))
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to retrieve report job"})
		return
	}

	writeJSON(w, http.StatusOK, mapJobResponse(job))
}

func mapJobResponse(job *entity.FinancialReportJob) reportresponse.FinancialReportJobResponse {
	response := reportresponse.FinancialReportJobResponse{
		ID:        job.ID,
		Status:    string(job.Status),
		StartDate: job.StartDate.Format("2006-01-02"),
		EndDate:   job.EndDate.Format("2006-01-02"),
		CreatedAt: job.CreatedAt,
		UpdatedAt: job.UpdatedAt,
		Error:     job.Error,
	}

	if job.Result != nil {
		daily := make([]reportresponse.DailyTransactionSummary, 0, len(job.Result.Daily))

		for _, item := range job.Result.Daily {
			daily = append(daily, reportresponse.DailyTransactionSummary{
				TransactionDate: item.TransactionDate.Format("2006-01-02"),
				Type:            item.Type,
				TotalAmount:     item.TotalAmount.String(),
			})
		}

		response.Result = &reportresponse.FinancialReportResult{
			Summary: reportresponse.FinancialSummaryResponse{
				TotalIncome:  job.Result.Summary.TotalIncome.String(),
				TotalExpense: job.Result.Summary.TotalExpense.String(),
				Balance:      job.Result.Summary.Balance.String(),
			},
			Daily:       daily,
			GeneratedAt: job.Result.GeneratedAt,
		}
	}

	return response
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
