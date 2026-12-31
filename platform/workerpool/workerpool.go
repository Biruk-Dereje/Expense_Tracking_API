package workerpool

import (
	"context"
	"folderstructure/internal/constant/errors"
	"log"
	"sync"
)

type Task func(ctx context.Context) error

type WorkerPool struct {
	tasks  chan Task
	wg     sync.WaitGroup
	once   sync.Once
	ctx    context.Context
	cancel context.CancelFunc

	maxWorkers int
	semaphores sync.Map

	started bool
	mu      sync.Mutex

	stopping bool

	submitWG sync.WaitGroup
	stopOnce sync.Once
	done     chan struct{}
	taskWG   sync.WaitGroup
}

func New(maxWorkers int, buffer int) *WorkerPool {
	if maxWorkers <= 0 {
		maxWorkers = 50
	}
	if buffer <= 0 {
		buffer = 1000
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &WorkerPool{
		tasks:      make(chan Task, buffer),
		maxWorkers: maxWorkers,
		ctx:        ctx,
		cancel:     cancel,
		done:       make(chan struct{}),
	}
}

func (p *WorkerPool) Start() {
	p.once.Do(func() {
		p.mu.Lock()
		defer p.mu.Unlock()

		if p.stopping {
			return
		}

		p.started = true

		// Register every worker before Stop can begin waiting.
		p.wg.Add(p.maxWorkers)

		for i := 0; i < p.maxWorkers; i++ {
			go p.worker(i)
		}
	})
}

func (p *WorkerPool) worker(id int) {
	defer p.wg.Done()

	for {
		select {
		case <-p.ctx.Done():
			return

		case task, ok := <-p.tasks:
			if !ok {
				return
			}
			func() {
				defer p.taskWG.Done()

				defer func() {
					if r := recover(); r != nil {
						log.Printf("Worker %d recovered from panic: %v", id, r)
					}
				}()

				if err := task(p.ctx); err != nil {
					log.Printf("Worker %d task failed: %v", id, err)
				}
			}()
		}
	}
}

func (p *WorkerPool) Submit(task Task) error {
	if task == nil {
		return errors.ErrInvalidInput.New("task cannot be nil")
	}
	p.mu.Lock()
	if !p.started {
		p.mu.Unlock()
		return errors.ErrPoolNotStarted.New("worker pool is not started")
	}

	if p.stopping {
		p.mu.Unlock()
		return errors.ErrPoolStopped.New("worker pool is stopping")
	}

	p.submitWG.Add(1)
	p.taskWG.Add(1)
	p.mu.Unlock()

	defer p.submitWG.Done()

	select {
	case <-p.ctx.Done():
		p.taskWG.Done()
		return p.ctx.Err()

	case p.tasks <- task:
		return nil
	}
}

func (p *WorkerPool) SubmitWithKey(key string, maxConcurrent int, task Task) error {
	if task == nil {
		return errors.ErrInvalidInput.New("task cannot be nil")
	}
	if maxConcurrent <= 0 {
		maxConcurrent = 1
	}

	val, _ := p.semaphores.LoadOrStore(key, make(chan struct{}, maxConcurrent))
	sem := val.(chan struct{})

	return p.Submit(func(ctx context.Context) error {
		select {
		case sem <- struct{}{}:
			defer func() { <-sem }()
		case <-ctx.Done():
			return ctx.Err()
		}

		return task(ctx)
	})
}

func (p *WorkerPool) Stop(ctx context.Context) error {
	p.stopOnce.Do(func() {
		p.mu.Lock()
		p.stopping = true
		p.mu.Unlock()

		go func() {
			p.submitWG.Wait()
			close(p.tasks)

			p.wg.Wait()

			// All workers have exited. Account for tasks still waiting in the queue.
			for range p.tasks {
				p.taskWG.Done()
			}

			close(p.done)
		}()
	})

	select {
	case <-p.done:
		p.cancel()
		return nil

	case <-ctx.Done():
		p.cancel()
		return ctx.Err()
	}
}

func (p *WorkerPool) Drain() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.taskWG.Wait()
}
