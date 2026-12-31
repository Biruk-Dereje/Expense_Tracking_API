package report

import (
	"context"
	"time"

	"folderstructure/internal/constant/entity"
	"folderstructure/internal/service"
	"folderstructure/platform/workerpool"

	"github.com/google/uuid"
)

type ReportService struct {
	manager     *Manager
	transaction service.Transaction
	workerPool  workerpool.Pool
}

func NewReportService(
	manager *Manager,
	transaction service.Transaction,
	workerPool workerpool.Pool,
) *ReportService {
	return &ReportService{
		manager:     manager,
		transaction: transaction,
		workerPool:  workerPool,
	}
}

// GenerateFinancialReport creates a report job and submits it
// for background processing.
func (s *ReportService) GenerateFinancialReport(
	userID uuid.UUID,
	startDate time.Time,
	endDate time.Time,
) (*entity.FinancialReportJob, error) {

	job, err := s.manager.CreateJob(userID, startDate, endDate)
	if err != nil {
		return nil, err
	}

	err = s.workerPool.Submit(func(ctx context.Context) error {
		if err := s.manager.UpdateStatus(
			job.ID,
			entity.ReportProcessing,
		); err != nil {
			return err
		}

		// Generate the report using the worker's context.
		summary, err := s.transaction.GetSummary(
			ctx,
			userID,
			startDate,
			endDate,
		)
		if err != nil {
			_ = s.manager.FailJob(job.ID, err)
			return err
		}

		dailySummary, err := s.transaction.GetDailySummary(
			ctx,
			userID,
			startDate,
			endDate,
		)
		if err != nil {
			_ = s.manager.FailJob(job.ID, err)
			return err
		}

		result := &entity.FinancialReport{
			Summary:     *summary,
			Daily:       dailySummary,
			GeneratedAt: time.Now(),
		}

		if err := s.manager.CompleteJob(job.ID, result); err != nil {
			_ = s.manager.FailJob(job.ID, err)
			return err
		}

		return nil
	})

	if err != nil {
		// The task could not be submitted. Mark the pending job failed.
		_ = s.manager.FailJob(job.ID, err)
		return nil, err
	}

	return job, nil
}

// GetJob retrieves a report job belonging to the requesting user.
func (s *ReportService) GetJob(
	jobID uuid.UUID,
	userID uuid.UUID,
) (*entity.FinancialReportJob, error) {
	return s.manager.GetJob(jobID, userID)
}
