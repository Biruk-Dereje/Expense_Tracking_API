package report

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"folderstructure/internal/constant/entity"

	"github.com/google/uuid"
)

func testDates() (time.Time, time.Time) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
	return start, end
}

func TestCreateJob(t *testing.T) {
	manager := NewManager()
	userID := uuid.New()
	start, end := testDates()

	job, err := manager.CreateJob(userID, start, end)
	if err != nil {
		t.Fatalf("CreateJob() error = %v", err)
	}

	if job.ID == uuid.Nil {
		t.Fatal("expected a valid job ID")
	}

	if job.UserID != userID {
		t.Fatal("unexpected user ID")
	}

	if job.Status != entity.ReportPending {
		t.Fatalf("expected pending status, got %s", job.Status)
	}

	if !job.StartDate.Equal(start) || !job.EndDate.Equal(end) {
		t.Fatal("unexpected report date range")
	}
}

func TestCreateJobInvalidInput(t *testing.T) {
	manager := NewManager()
	userID := uuid.New()
	start, end := testDates()

	tests := []struct {
		name      string
		userID    uuid.UUID
		startDate time.Time
		endDate   time.Time
	}{
		{"empty user ID", uuid.Nil, start, end},
		{"empty start date", userID, time.Time{}, end},
		{"empty end date", userID, start, time.Time{}},
		{"end date before start date", userID, end, start},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job, err := manager.CreateJob(
				tt.userID,
				tt.startDate,
				tt.endDate,
			)

			if err == nil {
				t.Fatal("expected an error")
			}

			if job != nil {
				t.Fatal("expected nil job")
			}
		})
	}
}

func TestGetJob(t *testing.T) {
	manager := NewManager()
	userID := uuid.New()
	start, end := testDates()

	created, err := manager.CreateJob(userID, start, end)
	if err != nil {
		t.Fatal(err)
	}

	job, err := manager.GetJob(created.ID, userID)
	if err != nil {
		t.Fatalf("GetJob() error = %v", err)
	}

	if job.ID != created.ID {
		t.Fatal("unexpected job ID")
	}

	if job.UserID != userID {
		t.Fatal("unexpected user ID")
	}
}

func TestGetJobInvalidInput(t *testing.T) {
	manager := NewManager()

	_, err := manager.GetJob(uuid.Nil, uuid.New())
	if err == nil {
		t.Fatal("expected an error for empty job ID")
	}

	_, err = manager.GetJob(uuid.New(), uuid.Nil)
	if err == nil {
		t.Fatal("expected an error for empty user ID")
	}
}

func TestGetJobNotFound(t *testing.T) {
	manager := NewManager()

	_, err := manager.GetJob(uuid.New(), uuid.New())
	if err == nil {
		t.Fatal("expected job not found error")
	}
}

func TestGetJobOwnership(t *testing.T) {
	manager := NewManager()
	start, end := testDates()

	ownerID := uuid.New()
	anotherUserID := uuid.New()

	job, err := manager.CreateJob(ownerID, start, end)
	if err != nil {
		t.Fatal(err)
	}

	_, err = manager.GetJob(job.ID, anotherUserID)
	if err == nil {
		t.Fatal("expected an error for another user's job")
	}
}

func TestCreateJobReturnsCopy(t *testing.T) {
	manager := NewManager()
	userID := uuid.New()
	start, end := testDates()

	created, err := manager.CreateJob(userID, start, end)
	if err != nil {
		t.Fatal(err)
	}

	created.Status = entity.ReportFailed
	created.UserID = uuid.New()

	stored, err := manager.GetJob(created.ID, userID)
	if err != nil {
		t.Fatal(err)
	}

	if stored.Status != entity.ReportPending {
		t.Fatal("modifying returned job changed stored status")
	}

	if stored.UserID != userID {
		t.Fatal("modifying returned job changed stored user ID")
	}
}

func TestGetJobReturnsCopy(t *testing.T) {
	manager := NewManager()
	userID := uuid.New()
	start, end := testDates()

	created, err := manager.CreateJob(userID, start, end)
	if err != nil {
		t.Fatal(err)
	}

	job, err := manager.GetJob(created.ID, userID)
	if err != nil {
		t.Fatal(err)
	}

	job.Status = entity.ReportFailed
	job.Error = "modified externally"

	stored, err := manager.GetJob(created.ID, userID)
	if err != nil {
		t.Fatal(err)
	}

	if stored.Status != entity.ReportPending {
		t.Fatal("modifying returned job changed stored status")
	}

	if stored.Error != "" {
		t.Fatal("modifying returned job changed stored error")
	}
}

func TestUpdateStatus(t *testing.T) {
	manager := NewManager()
	userID := uuid.New()
	start, end := testDates()

	job, err := manager.CreateJob(userID, start, end)
	if err != nil {
		t.Fatal(err)
	}

	if err := manager.UpdateStatus(job.ID, entity.ReportProcessing); err != nil {
		t.Fatalf("pending to processing failed: %v", err)
	}

	if err := manager.UpdateStatus(job.ID, entity.ReportCompleted); err != nil {
		t.Fatalf("processing to completed failed: %v", err)
	}

	stored, err := manager.GetJob(job.ID, userID)
	if err != nil {
		t.Fatal(err)
	}

	if stored.Status != entity.ReportCompleted {
		t.Fatalf("expected completed, got %s", stored.Status)
	}
}

func TestUpdateStatusInvalidTransitions(t *testing.T) {
	manager := NewManager()
	userID := uuid.New()
	start, end := testDates()

	job, err := manager.CreateJob(userID, start, end)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		status entity.ReportStatus
	}{
		{"pending to completed", entity.ReportCompleted},
		{"pending to failed", entity.ReportFailed},
		{"pending to pending", entity.ReportPending},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := manager.UpdateStatus(job.ID, tt.status)
			if err == nil {
				t.Fatal("expected invalid transition error")
			}
		})
	}
}

func TestUpdateStatusNotFound(t *testing.T) {
	manager := NewManager()

	err := manager.UpdateStatus(uuid.New(), entity.ReportProcessing)
	if err == nil {
		t.Fatal("expected job not found error")
	}
}

func TestUpdateStatusEmptyID(t *testing.T) {
	manager := NewManager()

	err := manager.UpdateStatus(uuid.Nil, entity.ReportProcessing)
	if err == nil {
		t.Fatal("expected an error for empty job ID")
	}
}

func TestCompleteJob(t *testing.T) {
	manager := NewManager()
	userID := uuid.New()
	start, end := testDates()

	job, err := manager.CreateJob(userID, start, end)
	if err != nil {
		t.Fatal(err)
	}

	if err := manager.UpdateStatus(job.ID, entity.ReportProcessing); err != nil {
		t.Fatal(err)
	}

	result := &entity.FinancialReport{
		GeneratedAt: time.Now(),
	}

	if err := manager.CompleteJob(job.ID, result); err != nil {
		t.Fatalf("CompleteJob() error = %v", err)
	}

	stored, err := manager.GetJob(job.ID, userID)
	if err != nil {
		t.Fatal(err)
	}

	if stored.Status != entity.ReportCompleted {
		t.Fatalf("expected completed status, got %s", stored.Status)
	}

	if stored.Result == nil {
		t.Fatal("expected stored report result")
	}
}

func TestCompleteJobInvalidInput(t *testing.T) {
	manager := NewManager()

	if err := manager.CompleteJob(uuid.Nil, &entity.FinancialReport{}); err == nil {
		t.Fatal("expected an error for empty job ID")
	}

	if err := manager.CompleteJob(uuid.New(), nil); err == nil {
		t.Fatal("expected an error for nil result")
	}
}

func TestCompleteJobInvalidState(t *testing.T) {
	manager := NewManager()
	userID := uuid.New()
	start, end := testDates()

	job, err := manager.CreateJob(userID, start, end)
	if err != nil {
		t.Fatal(err)
	}

	err = manager.CompleteJob(job.ID, &entity.FinancialReport{})
	if err == nil {
		t.Fatal("expected invalid job state error")
	}
}

func TestCompleteJobNotFound(t *testing.T) {
	manager := NewManager()

	err := manager.CompleteJob(uuid.New(), &entity.FinancialReport{})
	if err == nil {
		t.Fatal("expected job not found error")
	}
}

func TestCompleteJobCopiesResult(t *testing.T) {
	manager := NewManager()
	userID := uuid.New()
	start, end := testDates()

	job, err := manager.CreateJob(userID, start, end)
	if err != nil {
		t.Fatal(err)
	}

	if err := manager.UpdateStatus(job.ID, entity.ReportProcessing); err != nil {
		t.Fatal(err)
	}

	result := &entity.FinancialReport{
		GeneratedAt: time.Now(),
		Daily: []entity.DailyTransactionSummary{
			{TransactionDate: start},
		},
	}

	if err := manager.CompleteJob(job.ID, result); err != nil {
		t.Fatal(err)
	}

	result.Daily[0].TransactionDate = end

	stored, err := manager.GetJob(job.ID, userID)
	if err != nil {
		t.Fatal(err)
	}

	if !stored.Result.Daily[0].TransactionDate.Equal(start) {
		t.Fatal("modifying input result changed stored report")
	}

	stored.Result.Daily[0].TransactionDate = end

	storedAgain, err := manager.GetJob(job.ID, userID)
	if err != nil {
		t.Fatal(err)
	}

	if !storedAgain.Result.Daily[0].TransactionDate.Equal(start) {
		t.Fatal("modifying returned result changed stored report")
	}
}

func TestFailJob(t *testing.T) {
	manager := NewManager()
	userID := uuid.New()
	start, end := testDates()

	job, err := manager.CreateJob(userID, start, end)
	if err != nil {
		t.Fatal(err)
	}

	if err := manager.UpdateStatus(job.ID, entity.ReportProcessing); err != nil {
		t.Fatal(err)
	}

	expectedErr := errors.New("report generation failed")

	if err := manager.FailJob(job.ID, expectedErr); err != nil {
		t.Fatalf("FailJob() error = %v", err)
	}

	stored, err := manager.GetJob(job.ID, userID)
	if err != nil {
		t.Fatal(err)
	}

	if stored.Status != entity.ReportFailed {
		t.Fatalf("expected failed status, got %s", stored.Status)
	}

	if stored.Error != expectedErr.Error() {
		t.Fatalf("unexpected error message: %s", stored.Error)
	}
}

func TestFailJobInvalidInput(t *testing.T) {
	manager := NewManager()

	if err := manager.FailJob(uuid.Nil, errors.New("failure")); err == nil {
		t.Fatal("expected an error for empty job ID")
	}

	if err := manager.FailJob(uuid.New(), nil); err == nil {
		t.Fatal("expected an error for nil job error")
	}
}

func TestFailJobInvalidState(t *testing.T) {
	manager := NewManager()
	userID := uuid.New()
	start, end := testDates()

	job, err := manager.CreateJob(userID, start, end)
	if err != nil {
		t.Fatal(err)
	}

	// Move the job to processing.
	if err := manager.UpdateStatus(job.ID, entity.ReportProcessing); err != nil {
		t.Fatal(err)
	}

	// Complete the job.
	result := &entity.FinancialReport{
		GeneratedAt: time.Now(),
	}

	if err := manager.CompleteJob(job.ID, result); err != nil {
		t.Fatal(err)
	}

	// A completed job must not be marked as failed.
	err = manager.FailJob(job.ID, errors.New("failure"))
	if err == nil {
		t.Fatal("expected invalid job state error")
	}
}

func TestFailJobNotFound(t *testing.T) {
	manager := NewManager()

	err := manager.FailJob(uuid.New(), errors.New("failure"))
	if err == nil {
		t.Fatal("expected job not found error")
	}
}

func TestConcurrentAccess(t *testing.T) {
	manager := NewManager()
	userID := uuid.New()
	start, end := testDates()

	job, err := manager.CreateJob(userID, start, end)
	if err != nil {
		t.Fatal(err)
	}

	if err := manager.UpdateStatus(job.ID, entity.ReportProcessing); err != nil {
		t.Fatal(err)
	}

	const readers = 50

	var wg sync.WaitGroup
	errCh := make(chan error, readers)

	wg.Add(readers)

	for i := 0; i < readers; i++ {
		go func() {
			defer wg.Done()

			for j := 0; j < 20; j++ {
				result, err := manager.GetJob(job.ID, userID)
				if err != nil {
					errCh <- err
					return
				}

				// Mutate the returned copy.
				result.Error = "external modification"
			}
		}()
	}

	// Update the job while readers are accessing it.
	if err := manager.CompleteJob(
		job.ID,
		&entity.FinancialReport{GeneratedAt: time.Now()},
	); err != nil {
		t.Fatal(err)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Errorf("concurrent GetJob() error: %v", err)
	}

	stored, err := manager.GetJob(job.ID, userID)
	if err != nil {
		t.Fatal(err)
	}

	if stored.Status != entity.ReportCompleted {
		t.Fatalf("expected completed status, got %s", stored.Status)
	}

	if stored.Error != "" {
		t.Fatal("external mutation affected stored job")
	}
}

func TestConcurrentCreateJobs(t *testing.T) {
	manager := NewManager()
	start, end := testDates()

	const totalJobs = 100

	var wg sync.WaitGroup
	ids := make(chan uuid.UUID, totalJobs)
	errCh := make(chan error, totalJobs)

	wg.Add(totalJobs)

	for i := 0; i < totalJobs; i++ {
		go func() {
			defer wg.Done()

			job, err := manager.CreateJob(uuid.New(), start, end)
			if err != nil {
				errCh <- err
				return
			}

			ids <- job.ID
		}()
	}

	wg.Wait()
	close(ids)
	close(errCh)

	for err := range errCh {
		t.Errorf("CreateJob() error: %v", err)
	}

	seen := make(map[uuid.UUID]bool)

	for id := range ids {
		if seen[id] {
			t.Errorf("duplicate job ID: %s", id)
		}
		seen[id] = true
	}

	if len(seen) != totalJobs {
		t.Fatalf("expected %d jobs, got %d", totalJobs, len(seen))
	}
}

func TestConcurrentStatusUpdates(t *testing.T) {
	manager := NewManager()
	userID := uuid.New()
	start, end := testDates()

	job, err := manager.CreateJob(userID, start, end)
	if err != nil {
		t.Fatal(err)
	}

	if err := manager.UpdateStatus(job.ID, entity.ReportProcessing); err != nil {
		t.Fatal(err)
	}

	const attempts = 20

	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0

	wg.Add(attempts)

	for i := 0; i < attempts; i++ {
		go func() {
			defer wg.Done()

			err := manager.CompleteJob(
				job.ID,
				&entity.FinancialReport{GeneratedAt: time.Now()},
			)

			if err == nil {
				mu.Lock()
				successes++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	if successes != 1 {
		t.Fatalf("expected exactly one successful completion, got %d", successes)
	}

	stored, err := manager.GetJob(job.ID, userID)
	if err != nil {
		t.Fatal(err)
	}

	if stored.Status != entity.ReportCompleted {
		t.Fatalf("expected completed status, got %s", stored.Status)
	}
}

func TestReportStatusTransitionsAreTerminal(t *testing.T) {
	manager := NewManager()
	userID := uuid.New()
	start, end := testDates()

	job, err := manager.CreateJob(userID, start, end)
	if err != nil {
		t.Fatal(err)
	}

	if err := manager.UpdateStatus(job.ID, entity.ReportProcessing); err != nil {
		t.Fatal(err)
	}

	if err := manager.FailJob(job.ID, fmt.Errorf("generation failed")); err != nil {
		t.Fatal(err)
	}

	if err := manager.UpdateStatus(job.ID, entity.ReportProcessing); err == nil {
		t.Fatal("expected failed job to be terminal")
	}

	if err := manager.CompleteJob(job.ID, &entity.FinancialReport{}); err == nil {
		t.Fatal("expected failed job not to be completed")
	}
}
