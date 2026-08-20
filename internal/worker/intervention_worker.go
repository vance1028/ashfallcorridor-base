package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"ashfall-corridor-control/internal/service"
)

type AshIncidentWorker struct {
	service  *service.Service
	interval time.Duration
	log      *slog.Logger
}

func NewAshIncidentWorker(svc *service.Service, interval time.Duration, logger *slog.Logger) *AshIncidentWorker {
	if interval <= 0 {
		interval = time.Minute
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &AshIncidentWorker{service: svc, interval: interval, log: logger}
}

func (w *AshIncidentWorker) Run(ctx context.Context) error {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if w.service == nil {
			return fmt.Errorf("safety_alert service is nil")
		}
		if err := w.reconcile(ctx); err != nil && ctx.Err() == nil {
			w.log.Error("safety_alert reconciliation failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (w *AshIncidentWorker) reconcile(ctx context.Context) error {
	items, err := w.service.DueAshIncidents(ctx, time.Now().UTC(), 100)
	if err != nil {
		return err
	}
	for _, item := range items {
		w.log.Warn("safety_alert is due", "clearance_job_id", item.ClearanceJobID, "kind", item.Kind, "due_at", item.DueAt)
	}
	return nil
}
