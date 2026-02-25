package dispatcher

import (
	"context"
	"log/slog"
	"time"
	"errors"

	"github.com/CollinsRen/goqueue/internal/store"
	"github.com/CollinsRen/goqueue/internal/worker"
	"github.com/jackc/pgx/v5"
)

type Dispatcher struct {
	store        store.Store
	pool         *worker.Pool
	pollInterval time.Duration
}

func NewDispatcher(store store.Store, pool *worker.Pool, pollInterval time.Duration) *Dispatcher {
	return &Dispatcher{
		store:        store,
		pool:         pool,
		pollInterval: pollInterval,
	}
}

func (d *Dispatcher) Start(ctx context.Context) {
	slog.Info("dispatcher started", "poll_interval", d.pollInterval)
	ticker := time.NewTicker(d.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.Info("dispatcher stopped")
			return
		case <-ticker.C:
			d.poll(ctx)
		}
	}
}

func (d *Dispatcher) poll(ctx context.Context) {
	job, err := d.store.ClaimJob(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return
		}
		slog.Error("claim job error", "error", err)
		return
	}
	if job != nil {
		slog.Info("dispatching job", "job_id", job.ID, "type", job.Type)
		d.pool.Submit(job)
	}
}