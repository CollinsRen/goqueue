package store

import(
	"context"
	"encoding/json"
	"time"
	"github.com/CollinsRen/goqueue/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store interface {
    CreateJob(ctx context.Context, job *models.Job) error
    GetJobByID(ctx context.Context, id uuid.UUID) (*models.Job, error)
    ClaimJob(ctx context.Context) (*models.Job, error)
    UpdateJobStatus(ctx context.Context, id uuid.UUID, status models.JobStatus) error
    ListJobs(ctx context.Context, status string, limit int) ([]*models.Job, error)
    MoveToDeadLetter(ctx context.Context, job *models.Job, errorHistory []string) error
	UpdateScheduledAt(ctx context.Context, id uuid.UUID, scheduledAt time.Time) error
	SetStartedAt(ctx context.Context, id uuid.UUID, t time.Time) error
	SetCompletedAt(ctx context.Context, id uuid.UUID, t time.Time) error
	ClearAllJobs(ctx context.Context) error
}

type PostgresStore struct {
    db *pgxpool.Pool
}

func NewPostgresStore(ctx context.Context, connString string) (*PostgresStore, error) {
    pool, err := pgxpool.New(ctx, connString)
    if err != nil {
        return nil, err
    }

    if err := pool.Ping(ctx); err != nil {
        return nil, err
    }

    return &PostgresStore{db: pool}, nil
}

func (s *PostgresStore) CreateJob(ctx context.Context, job *models.Job) error {
    query := `
        INSERT INTO jobs (id, type, payload, status, priority, max_retries, scheduled_at, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
    `
    _, err := s.db.Exec(ctx, query,
        job.ID,
        job.Type,
        job.Payload,
        job.Status,
        job.Priority,
        job.MaxRetries,
        job.ScheduledAt,
        job.CreatedAt,
        job.UpdatedAt,
    )
    return err
}

func (s *PostgresStore) GetJobByID(ctx context.Context, id uuid.UUID) (*models.Job, error) {
	query := `
        SELECT id, type, payload, status, priority, attempt, max_retries,
               scheduled_at, created_at, updated_at, started_at, completed_at,
               result, COALESCE(last_error, '')
        FROM jobs
        WHERE id = $1
    `
	job := &models.Job{}
	err := s.db.QueryRow(ctx, query, id).Scan(
        &job.ID,
        &job.Type,
        &job.Payload,
        &job.Status,
        &job.Priority,
        &job.Attempt,
        &job.MaxRetries,
        &job.ScheduledAt,
        &job.CreatedAt,
        &job.UpdatedAt,
        &job.StartedAt,
        &job.CompletedAt,
        &job.Result,
        &job.LastError,
    )
    if err != nil {
        return nil, err
    }
    return job, nil
}

func (s *PostgresStore) ClaimJob(ctx context.Context) (*models.Job, error) {
    query := `
        SELECT id, type, payload, status, priority, attempt, max_retries,
               scheduled_at, created_at, updated_at, started_at, completed_at,
               result, COALESCE(last_error, '')
        FROM jobs
        WHERE status = 'pending'
          AND scheduled_at <= NOW()
        ORDER BY priority DESC, created_at ASC
        LIMIT 1
        FOR UPDATE SKIP LOCKED
    `
    job := &models.Job{}
    err := s.db.QueryRow(ctx, query).Scan(
        &job.ID,
        &job.Type,
        &job.Payload,
        &job.Status,
        &job.Priority,
        &job.Attempt,
        &job.MaxRetries,
        &job.ScheduledAt,
        &job.CreatedAt,
        &job.UpdatedAt,
        &job.StartedAt,
        &job.CompletedAt,
        &job.Result,
        &job.LastError,
    )
    if err != nil {
        return nil, err
    }

    _, err = s.db.Exec(ctx,
        `UPDATE jobs SET status = 'claimed', updated_at = NOW() WHERE id = $1`,
        job.ID,
    )
    if err != nil {
        return nil, err
    }

    return job, nil
}

func (s *PostgresStore) UpdateJobStatus(ctx context.Context, id uuid.UUID, status models.JobStatus) error {
	query := `
		UPDATE jobs SET status = $1, updated_at = NOW() WHERE id = $2
	`
	_, err := s.db.Exec(ctx, query, status, id)
	return err
}

func (s *PostgresStore) ListJobs(ctx context.Context, status string, limit int) ([]*models.Job, error) {
	query := `
		SELECT id, type, payload, status, priority, attempt, max_retries,
               scheduled_at, created_at, updated_at, started_at, completed_at,
               result, COALESCE(last_error, '')
        FROM jobs
        WHERE ($1 = '' OR status = $1)
        ORDER BY priority DESC, created_at ASC
        LIMIT $2
	`
	rows, err := s.db.Query(ctx, query, status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	jobs := []*models.Job{}
	for rows.Next() {
		job := &models.Job{}
		err := rows.Scan(
			&job.ID,
			&job.Type,
			&job.Payload,
			&job.Status,
			&job.Priority,
			&job.Attempt,
			&job.MaxRetries,
			&job.ScheduledAt,
			&job.CreatedAt,
			&job.UpdatedAt,
			&job.StartedAt,
			&job.CompletedAt,
			&job.Result,
			&job.LastError,
		)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}

	return jobs, nil
}

func (s *PostgresStore) MoveToDeadLetter(ctx context.Context, job *models.Job, errorHistory []string) error {
	errorJSON, err := json.Marshal(errorHistory)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(ctx,
		`INSERT INTO dead_letter_jobs (original_id, type, payload, error_history)
		VALUES ($1, $2, $3, $4)`,
		job.ID, job.Type, job.Payload, errorJSON,
	)
	if err != nil{
		return err
	}
	
	_, err = s.db.Exec(ctx, 
		`UPDATE jobs SET status = 'failed', updated_at = NOW() WHERE id = $1`,
		job.ID,
	)
	return err
}

func (s *PostgresStore) UpdateScheduledAt(ctx context.Context, id uuid.UUID, scheduledAt time.Time) error {
    _, err := s.db.Exec(ctx,
        `UPDATE jobs SET scheduled_at = $1, updated_at = NOW() WHERE id = $2`,
        scheduledAt, id,
    )
    return err
}

func (s *PostgresStore) SetStartedAt(ctx context.Context, id uuid.UUID, t time.Time) error {
	_, err := s.db.Exec(ctx,
		`UPDATE jobs SET started_at = $1, updated_at = NOW() WHERE id = $2`,
		t, id,
	)
	return err
}

func (s *PostgresStore) SetCompletedAt(ctx context.Context, id uuid.UUID, t time.Time) error {
	_, err := s.db.Exec(ctx,
		`UPDATE jobs SET completed_at = $1, updated_at = NOW() WHERE id = $2`,
		t, id,
	)
	return err
}

func (s *PostgresStore) ClearAllJobs(ctx context.Context) error {
    _, err := s.db.Exec(ctx, `TRUNCATE jobs, dead_letter_jobs`)
    return err
}