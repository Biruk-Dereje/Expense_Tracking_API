package report

import (
	"folderstructure/internal/constant/entity"
	"folderstructure/internal/constant/errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Manager struct {
	mu   sync.RWMutex
	jobs map[string]*entity.FinancialReportJob
}

func NewManager() *Manager {
	return &Manager{
		jobs: make(map[string]*entity.FinancialReportJob),
	}
}

func (m *Manager) CreateJob(
	userID uuid.UUID,
	startDate time.Time,
	endDate time.Time,
) (*entity.FinancialReportJob, error) {
	if userID == uuid.Nil {
		return nil, errors.ErrInvalidUserInput.New("User ID cannot be empty")
	}

	if startDate.IsZero() || endDate.IsZero() || endDate.Before(startDate) {
		return nil, errors.ErrInvalidUserInput.New("Invalid report date range")
	}

	now := time.Now()

	job := &entity.FinancialReportJob{
		ID:        uuid.New(),
		UserID:    userID,
		StartDate: startDate,
		EndDate:   endDate,
		Status:    entity.ReportPending,
		CreatedAt: now,
		UpdatedAt: now,
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.jobs[job.ID.String()] = cloneJob(job)

	return cloneJob(job), nil
}

func (m *Manager) GetJob(
	jobID uuid.UUID,
	userID uuid.UUID,
) (*entity.FinancialReportJob, error) {
	if jobID == uuid.Nil || userID == uuid.Nil {
		return nil, errors.ErrInvalidUserInput.New("Invalid Job ID or User ID")
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	job, exists := m.jobs[jobID.String()]
	if !exists {
		return nil, errors.ErrReportJobNotFound.New("report job not found")
	}

	if job.UserID != userID {
		return nil, errors.ErrReportJobNotFound.New("report job not found")
	}

	return cloneJob(job), nil

}

func (m *Manager) UpdateStatus(
	jobID uuid.UUID,
	status entity.ReportStatus,
) error {

	if jobID == uuid.Nil {
		return errors.ErrInvalidUserInput.New("job ID cannot be empty")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	job, exists := m.jobs[jobID.String()]
	if !exists {
		return errors.ErrReportJobNotFound.New("report job not found")
	}

	validTransition := false

	switch job.Status {
	case entity.ReportPending:
		validTransition = status == entity.ReportProcessing
	case entity.ReportProcessing:
		validTransition = status == entity.ReportCompleted ||
			status == entity.ReportFailed
	}

	if !validTransition {
		return errors.ErrInvalidReportJobState.New(
			"invalid report status transition",
		)
	}

	job.Status = status
	job.UpdatedAt = time.Now()

	return nil
}

func (m *Manager) CompleteJob(
	jobID uuid.UUID,
	result *entity.FinancialReport,
) error {

	if jobID == uuid.Nil || result == nil {
		return errors.ErrInvalidUserInput.New(
			"job ID and report result are required",
		)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	job, exists := m.jobs[jobID.String()]
	if !exists {
		return errors.ErrReportJobNotFound.New("report job not found")
	}

	if job.Status != entity.ReportProcessing {
		return errors.ErrInvalidReportJobState.New(
			"only processing jobs can be completed",
		)
	}

	job.Result = cloneReport(result)
	job.Status = entity.ReportCompleted
	job.UpdatedAt = time.Now()

	return nil
}

func (m *Manager) FailJob(
	jobID uuid.UUID,
	jobErr error,
) error {
	if jobID == uuid.Nil || jobErr == nil {
		return errors.ErrInvalidUserInput.New(
			"job ID and error are required",
		)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	job, exists := m.jobs[jobID.String()]
	if !exists {
		return errors.ErrReportJobNotFound.New("report job not found")
	}

	if job.Status != entity.ReportPending &&
		job.Status != entity.ReportProcessing {
		return errors.ErrInvalidReportJobState.New(
			"only pending or processing jobs can fail",
		)
	}

	job.Status = entity.ReportFailed
	job.Error = jobErr.Error()
	job.UpdatedAt = time.Now()

	return nil
}

func cloneJob(job *entity.FinancialReportJob) *entity.FinancialReportJob {
	if job == nil {
		return nil
	}

	cloned := *job

	if job.Result != nil {
		cloned.Result = cloneReport(job.Result)
	}

	return &cloned
}

func cloneReport(result *entity.FinancialReport) *entity.FinancialReport {
	if result == nil {
		return nil
	}

	cloned := *result
	cloned.Daily = append([]entity.DailyTransactionSummary(nil), result.Daily...)

	return &cloned
}
