package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/banjirGaYa/backend/internal/api"
	"github.com/banjirGaYa/backend/internal/db"
	"github.com/banjirGaYa/backend/internal/scheduler"
	"github.com/banjirGaYa/backend/pkg/config"
)

func main() {
	cfg := config.Load()

	pool, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	if pool != nil {
		defer pool.Close()
		log.Println("connected to PostgreSQL")
	} else {
		log.Println("no DATABASE_URL set — DB-backed factors will be unavailable")
	}

	// Signal-aware context so the scheduler goroutine shuts down cleanly on
	// SIGINT / SIGTERM alongside the HTTP server.
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Start the daily news ingestion scheduler (no-op if DB or API key is absent).
	scheduler.NewNewsIngestionScheduler(pool, cfg).Start(ctx)

	router := api.NewRouter(cfg, pool)

	log.Printf("BanjirGaYa backend starting on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
