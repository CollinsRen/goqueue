package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
	"strconv"

	"github.com/CollinsRen/goqueue/internal/models"
	"github.com/CollinsRen/goqueue/internal/store"
	"github.com/google/uuid"
)

type Server struct {
	store  store.Store
	router *http.ServeMux
}


func NewServer(store store.Store) *Server {
	s := &Server{
		store:  store,
		router: http.NewServeMux(),
	}
	s.registerRoutes()
	return s
}

func (s *Server) handleClearJobs(w http.ResponseWriter, r *http.Request) {
    err := s.store.ClearAllJobs(r.Context())
    if err != nil {
        writeError(w, http.StatusInternalServerError, "failed to clear jobs")
        return
    }
    writeJSON(w, http.StatusOK, map[string]string{"status": "cleared"})
}


func (s *Server) registerRoutes() {
	s.router.HandleFunc("POST /jobs", s.handleCreateJob)
	s.router.HandleFunc("GET /jobs", s.handleListJobs)
	s.router.HandleFunc("GET /jobs/{id}", s.handleGetJob)
	s.router.HandleFunc("GET /healthz", s.handleHealth)
	s.router.HandleFunc("DELETE /jobs", s.handleClearJobs)
}

func (s *Server) Start(ctx context.Context, addr string) error {
	srv := &http.Server{
		Addr:    addr,
		Handler: s.router,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdownCtx)
	}()

	slog.Info("api server started", "addr", addr)
	return srv.ListenAndServe()
}

func (s *Server) handleCreateJob(w http.ResponseWriter, r *http.Request) {
	var req models.CreateJobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	payload, err := json.Marshal(req.Payload)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid payload")
		return
	}

	if req.MaxRetries == 0 {
		req.MaxRetries = 3
	}

	job := &models.Job{
		ID:          uuid.New(),
		Type:        req.Type,
		Payload:     payload,
		Status:      models.StatusPending,
		Priority:    req.Priority,
		MaxRetries:  req.MaxRetries,
		ScheduledAt: time.Now(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.store.CreateJob(r.Context(), job); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create job")
		return
	}

	writeJSON(w, http.StatusCreated, job)
}

func (s *Server) handleGetJob(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid job id")
		return
	}

	job, err := s.store.GetJobByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "job not found")
		return
	}

	writeJSON(w, http.StatusOK, job)
}

func (s *Server) handleListJobs(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
    limitStr := r.URL.Query().Get("limit")
    limit := 50
    if limitStr != "" {
        if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
            limit = l
        }
    }
    jobs, err := s.store.ListJobs(r.Context(), status, limit)
    if err != nil {
        writeError(w, http.StatusInternalServerError, "failed to list jobs")
        return
    }
    writeJSON(w, http.StatusOK, jobs)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}