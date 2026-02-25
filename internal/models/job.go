package models

import (
	"time"

	"github.com/google/uuid"
)

// JobStatus is the current state of a job in its lifecycle
type JobStatus string

const (
	StatusPending   JobStatus = "pending"
	StatusClaimed   JobStatus = "claimed"
	StatusRunning   JobStatus = "running"
	StatusCompleted JobStatus = "completed"
	StatusFailed    JobStatus = "failed"
)

// Job represents a single unit of work in the queue
type Job struct {
	ID          uuid.UUID  `json:"id"`
	Type        string     `json:"type"`
	Payload     []byte     `json:"payload"`      // raw JSON, different per job type
	Status      JobStatus  `json:"status"`
	Priority    int        `json:"priority"`      // higher number = higher priority
	Attempt     int        `json:"attempt"`       // how many times this job has been tried
	MaxRetries  int        `json:"max_retries"`
	ScheduledAt time.Time  `json:"scheduled_at"`  // when the job is eligible to run
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	StartedAt   *time.Time `json:"started_at"`    // nil until a worker picks it up
	CompletedAt *time.Time `json:"completed_at"`  // nil until finished
	Result      []byte     `json:"result"`        // raw JSON result, nil until completed
	LastError   string     `json:"last_error"`    // last failure message if any
}

// CreateJobRequest is what the client sends when submitting a new job
type CreateJobRequest struct {
	Type       string         `json:"type"`
	Payload    map[string]any `json:"payload"`
	Priority   int            `json:"priority"`
	MaxRetries int            `json:"max_retries"`
}