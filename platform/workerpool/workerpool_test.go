package workerpool

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestNewWorkerPool(t *testing.T) {
	pool := New(3, 10)

	if pool.maxWorkers != 3 {
		t.Errorf("expected 3 workers, got %d", pool.maxWorkers)
	}

	if cap(pool.tasks) != 10 {
		t.Errorf("expected buffer capacity 10, got %d", cap(pool.tasks))
	}

	if pool.ctx == nil {
		t.Error("expected context to be initialized")
	}

	if pool.cancel == nil {
		t.Error("expected cancel function to be initialized")
	}
}

func TestNewWorkerPoolDefaults(t *testing.T) {
	pool := New(0, 0)

	if pool.maxWorkers != 50 {
		t.Errorf("expected default 50 workers, got %d", pool.maxWorkers)
	}

	if cap(pool.tasks) != 1000 {
		t.Errorf("expected default buffer 1000, got %d", cap(pool.tasks))
	}
}

func TestWorkerPoolExecutesTask(t *testing.T) {
	pool := New(3, 10)
	pool.Start()

	completed := make(chan struct{})

	err := pool.Submit(func(ctx context.Context) error {
		close(completed)
		return nil
	})

	if err != nil {
		t.Fatalf("failed to submit task: %v", err)
	}

	select {
	case <-completed:
		// Task executed successfully.

	case <-time.After(2 * time.Second):
		t.Fatal("task was not executed within the expected time")
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Second,
	)
	defer cancel()

	if err := pool.Stop(shutdownCtx); err != nil {
		t.Fatalf("failed to stop worker pool: %v", err)
	}
}
func TestSubmitBeforeStart(t *testing.T) {
	pool := New(3, 10)

	err := pool.Submit(func(ctx context.Context) error {
		return nil
	})

	if err == nil {
		t.Fatal("expected an error when submitting before pool starts")
	}
}

func TestSubmitWithKey(t *testing.T) {
	pool := New(5, 10)
	pool.Start()

	var mu sync.Mutex
	active := 0
	maxObserved := 0

	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Add(1)

		err := pool.SubmitWithKey("user-1", 2, func(ctx context.Context) error {
			defer wg.Done()

			mu.Lock()
			active++

			if active > maxObserved {
				maxObserved = active
			}
			mu.Unlock()

			time.Sleep(100 * time.Millisecond)

			mu.Lock()
			active--
			mu.Unlock()

			return nil
		})

		if err != nil {
			wg.Done()
			t.Fatalf("failed to submit task: %v", err)
		}
	}

	wg.Wait()

	if maxObserved > 2 {
		t.Fatalf("expected maximum 2 concurrent tasks, observed %d", maxObserved)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := pool.Stop(shutdownCtx); err != nil {
		t.Fatalf("failed to stop worker pool: %v", err)
	}
}

func TestStopCancelsRunningTask(t *testing.T) {
	pool := New(1, 10)
	pool.Start()

	started := make(chan struct{})
	cancelled := make(chan struct{})

	err := pool.Submit(func(ctx context.Context) error {
		close(started)

		<-ctx.Done()
		close(cancelled)

		return ctx.Err()
	})

	if err != nil {
		t.Fatal(err)
	}

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("task did not start")
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		200*time.Millisecond,
	)
	defer cancel()

	err = pool.Stop(shutdownCtx)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got: %v", err)
	}

	select {
	case <-cancelled:
	case <-time.After(time.Second):
		t.Fatal("running task did not receive cancellation")
	}

	// Wait for the shutdown goroutine to finish.
	finalCtx, finalCancel := context.WithTimeout(
		context.Background(),
		2*time.Second,
	)
	defer finalCancel()

	if err := pool.Stop(finalCtx); err != nil {
		t.Fatalf("pool did not finish shutting down: %v", err)
	}
}

func TestStopDrainsQueuedTasks(t *testing.T) {
	pool := New(1, 10)
	pool.Start()

	started := make(chan struct{})
	release := make(chan struct{})
	completed := make(chan struct{}, 5)

	// Submit the first task and hold it until we release it.
	err := pool.Submit(func(ctx context.Context) error {
		close(started)
		<-release
		completed <- struct{}{}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("first task did not start")
	}

	// Submit four more tasks while the first task is running.
	for i := 0; i < 4; i++ {
		err := pool.Submit(func(ctx context.Context) error {
			completed <- struct{}{}
			return nil
		})
		if err != nil {
			t.Fatalf("failed to submit task %d: %v", i+2, err)
		}
	}

	// Start graceful shutdown.
	stopResult := make(chan error, 1)

	go func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			3*time.Second,
		)
		defer cancel()

		stopResult <- pool.Stop(ctx)
	}()

	// Release the first task so the worker can process the queue.
	close(release)

	select {
	case err := <-stopResult:
		if err != nil {
			t.Fatalf("graceful shutdown failed: %v", err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("worker pool did not shut down")
	}

	// Verify that all five accepted tasks completed.
	if got := len(completed); got != 5 {
		t.Fatalf("expected 5 completed tasks, got %d", got)
	}
}

func TestDrainWaitsForTasks(t *testing.T) {
	pool := New(2, 10)
	pool.Start()

	completed := make(chan struct{}, 3)

	for i := 0; i < 3; i++ {
		err := pool.Submit(func(ctx context.Context) error {
			time.Sleep(100 * time.Millisecond)
			completed <- struct{}{}
			return nil
		})

		if err != nil {
			t.Fatal(err)
		}
	}

	pool.Drain()

	if len(completed) != 3 {
		t.Fatalf("expected 3 completed tasks, got %d", len(completed))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := pool.Stop(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestStartMultipleTimes(t *testing.T) {
	pool := New(3, 10)

	pool.Start()
	pool.Start()
	pool.Start()

	if !pool.started {
		t.Fatal("expected pool to be started")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := pool.Stop(ctx); err != nil {
		t.Fatalf("failed to stop pool: %v", err)
	}
}

func TestStopMultipleTimes(t *testing.T) {
	pool := New(2, 10)
	pool.Start()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := pool.Stop(ctx); err != nil {
		t.Fatalf("first stop failed: %v", err)
	}

	if err := pool.Stop(ctx); err != nil {
		t.Fatalf("second stop failed: %v", err)
	}
}

func TestStopBeforeStart(t *testing.T) {
	pool := New(2, 10)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := pool.Stop(ctx); err != nil {
		t.Fatalf("stop before start failed: %v", err)
	}
}

func TestConcurrentSubmitAndStop(t *testing.T) {
	pool := New(5, 20)
	pool.Start()

	const totalTasks = 100

	var submitters sync.WaitGroup
	var mu sync.Mutex

	accepted := 0
	completed := 0

	start := make(chan struct{})

	for i := 0; i < totalTasks; i++ {
		submitters.Add(1)

		go func() {
			defer submitters.Done()

			<-start

			err := pool.Submit(func(ctx context.Context) error {
				time.Sleep(5 * time.Millisecond)

				mu.Lock()
				completed++
				mu.Unlock()

				return nil
			})

			if err == nil {
				mu.Lock()
				accepted++
				mu.Unlock()
			}
		}()
	}

	// Allow submissions and shutdown to race.
	close(start)

	stopResult := make(chan error, 1)

	go func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		stopResult <- pool.Stop(ctx)
	}()

	select {
	case err := <-stopResult:
		if err != nil {
			t.Fatalf("failed to stop pool: %v", err)
		}

	case <-time.After(6 * time.Second):
		t.Fatal("worker pool shutdown timed out")
	}

	submitters.Wait()

	mu.Lock()
	defer mu.Unlock()

	if completed != accepted {
		t.Fatalf(
			"expected %d completed tasks, got %d",
			accepted,
			completed,
		)
	}

	t.Logf("Accepted tasks: %d", accepted)
	t.Logf("Completed tasks: %d", completed)
}

func TestCancelledSubmissionDoesNotBlockDrain(t *testing.T) {
	pool := New(1, 1)

	// Use an unbuffered channel so a second submission must wait
	// while the first task is running.
	pool.tasks = make(chan Task)

	pool.Start()

	taskStarted := make(chan struct{})

	err := pool.Submit(func(ctx context.Context) error {
		close(taskStarted)
		<-ctx.Done()
		return ctx.Err()
	})

	if err != nil {
		t.Fatalf("failed to submit first task: %v", err)
	}

	<-taskStarted

	submitResult := make(chan error, 1)

	go func() {
		submitResult <- pool.Submit(func(ctx context.Context) error {
			return nil
		})
	}()

	// Give the second submission time to block on the unbuffered channel.
	time.Sleep(50 * time.Millisecond)

	stopCtx, cancel := context.WithTimeout(
		context.Background(),
		100*time.Millisecond,
	)
	defer cancel()

	stopErr := pool.Stop(stopCtx)

	if !errors.Is(stopErr, context.DeadlineExceeded) {
		t.Fatalf("expected shutdown timeout, got: %v", stopErr)
	}

	// Wait for the shutdown process to finish after cancellation.
	waitCtx, waitCancel := context.WithTimeout(
		context.Background(),
		2*time.Second,
	)
	defer waitCancel()

	if err := pool.Stop(waitCtx); err != nil {
		t.Fatalf("failed to finish shutdown: %v", err)
	}

	if err := <-submitResult; !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancelled submission, got: %v", err)
	}

	drainDone := make(chan struct{})

	go func() {
		pool.Drain()
		close(drainDone)
	}()

	select {
	case <-drainDone:
		// Drain completed successfully.
	case <-time.After(2 * time.Second):
		t.Fatal("Drain is blocked by a cancelled submission")
	}
}

func TestSubmitNilTask(t *testing.T) {
	pool := New(2, 10)
	pool.Start()

	err := pool.Submit(nil)

	if err == nil {
		t.Fatal("expected error when submitting nil task")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Second,
	)
	defer cancel()

	if err := pool.Stop(ctx); err != nil {
		t.Fatalf("failed to stop worker pool: %v", err)
	}
}

func TestForcedShutdownAccountsForQueuedTasks(t *testing.T) {
	pool := New(1, 5)
	pool.Start()

	started := make(chan struct{})

	// Keep the only worker occupied until shutdown cancels it.
	err := pool.Submit(func(ctx context.Context) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	})

	if err != nil {
		t.Fatal(err)
	}

	<-started

	// These tasks remain queued while the only worker is occupied.
	for i := 0; i < 3; i++ {
		err := pool.Submit(func(ctx context.Context) error {
			return nil
		})

		if err != nil {
			t.Fatalf("failed to submit queued task: %v", err)
		}
	}

	// Force shutdown by using a short deadline.
	stopCtx, cancel := context.WithTimeout(
		context.Background(),
		100*time.Millisecond,
	)
	defer cancel()

	err = pool.Stop(stopCtx)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected shutdown timeout, got: %v", err)
	}

	// Wait for the background shutdown cleanup to finish.
	finalCtx, finalCancel := context.WithTimeout(
		context.Background(),
		2*time.Second,
	)
	defer finalCancel()

	if err := pool.Stop(finalCtx); err != nil {
		t.Fatalf("failed to finish shutdown: %v", err)
	}

	// Drain must not hang because of abandoned queued tasks.
	drainDone := make(chan struct{})

	go func() {
		pool.Drain()
		close(drainDone)
	}()

	select {
	case <-drainDone:
	case <-time.After(2 * time.Second):
		t.Fatal("Drain blocked after forced shutdown")
	}
}

func TestSubmitWithKeyNilTask(t *testing.T) {
	pool := New(1, 5)
	pool.Start()

	err := pool.SubmitWithKey("user-1", 1, nil)
	if err == nil {
		t.Fatal("expected error when submitting nil task")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := pool.Stop(ctx); err != nil {
		t.Fatalf("failed to stop worker pool: %v", err)
	}
}
