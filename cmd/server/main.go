package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/CollinsRen/goqueue/internal/api"
	"github.com/CollinsRen/goqueue/internal/dispatcher"
	"github.com/CollinsRen/goqueue/internal/handlers"
	"github.com/CollinsRen/goqueue/internal/store"
	"github.com/CollinsRen/goqueue/internal/worker"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	connString := os.Getenv("DATABASE_URL")
	if connString == "" {
		connString = "postgres://goqueue:goqueue@localhost:5432/goqueue"
	}

	pgStore, err := store.NewPostgresStore(ctx, connString)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	slog.Info("connected to database")

	registry := worker.NewRegistry()
	registry.Register("send_email", handlers.SendEmail)
	registry.Register("resize_image", handlers.ResizeImage)
	registry.Register("generate_report", handlers.GenerateReport)

	pool := worker.NewPool(pgStore, registry, 10)
	pool.Start(ctx)

	disp := dispatcher.NewDispatcher(pgStore, pool, 500*time.Millisecond)
	go disp.Start(ctx)

	server := api.NewServer(pgStore)
	if err := server.Start(ctx, ":8080"); err != nil {
		slog.Info("server stopped", "reason", err)
	}
}