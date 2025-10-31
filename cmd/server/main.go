package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/okello23/Gords/internal/config"
	"github.com/okello23/Gords/internal/db"
	"github.com/okello23/Gords/internal/handlers"
	"github.com/okello23/Gords/internal/httpx"
	"github.com/okello23/Gords/internal/ingest"
)

func main() {
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db connect error: %v", err)
	}
	repo := db.NewPatientRepo(pool)

	q := ingest.NewQueue(cfg.Workers, repo)
	q.Start(ctx)

	h := handlers.HandlerSet{Pool: pool, Patients: repo, MaxBody: cfg.MaxBodyBytes, Ingest: q}
	r := httpx.NewRouter(cfg, h)

	addr := ":" + cfg.Port
	log.Printf("FHIR/HL7 API listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("http server error: %v", err)
	}
}
