package worker

import (
	"context"
	"log/slog"
	"time"

	"github.com/CollinsRen/goqueue/internal/models"
	"github.com/CollinsRen/goqueue/internal/store"
)

type Pool struct {
	store    store.Store
	registry *Registry
	jobCh    chan *models.Job
	workers  int
}

func NewPool(store store.Store, registry *Registry, workers int) *Pool {
	return &Pool{
		store:    store,
		registry: registry,
		jobCh:    make(chan *models.Job, workers*2),
		workers:  workers,
	}
}

func (p *Pool) Start(ctx context.Context) {
	for i := 0; i < p.workers; i++ {
		go p.runWorker(ctx, i)
	}
	slog.Info("worker pool started", "workers", p.workers)
}

func (p *Pool) Submit(job *models.Job) {
	p.jobCh <- job
}

func (p *Pool) runWorker(ctx context.Context, id int) {
	slog.Info("worker started", "worker_id", id)
	for {
		select {
		case <-ctx.Done():
			slog.Info("worker stopped", "worker_id", id)
			return
		case job := <-p.jobCh:
			p.processJob(ctx, job, id)
		}
	}
}

func (p *Pool) processJob(ctx context.Context, job *models.Job, workerID int) {
	slog.Info("processing job", "worker_id", workerID, "job_id", job.ID, "type", job.Type)

	handler, err := p.registry.Get(job.Type)
	if err != nil {
		slog.Error("no handler found", "job_type", job.Type)
		p.store.UpdateJobStatus(ctx, job.ID, models.StatusFailed)
		return
	}

	p.store.UpdateJobStatus(ctx, job.ID, models.StatusRunning)
	p.store.SetStartedAt(ctx, job.ID, time.Now())

	err = handler(ctx, job.Payload)
	if err != nil {
		slog.Error("job failed", "job_id", job.ID, "error", err)
		job.Attempt++
		if job.Attempt >= job.MaxRetries {
			p.store.MoveToDeadLetter(ctx, job, []string{err.Error()})
		} else {
			nextRun := time.Now().Add(time.Duration(job.Attempt*job.Attempt) * 5 * time.Second)
			p.store.UpdateJobStatus(ctx, job.ID, models.StatusPending)
			p.store.UpdateScheduledAt(ctx, job.ID, nextRun)
		}
		return
	}

	p.store.UpdateJobStatus(ctx, job.ID, models.StatusCompleted)
	p.store.SetCompletedAt(ctx, job.ID, time.Now())
	slog.Info("job completed", "worker_id", workerID, "job_id", job.ID)
}