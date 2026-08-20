package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"ashfall-corridor-control/internal/domain"
)

type ClearanceJobExpiryRepository interface {
	ExpiringClearanceJobs(context.Context, time.Time, int) ([]domain.ClearanceJob, error)
}

type ClearanceJobExpiryReconciler struct {
	repo    ClearanceJobExpiryRepository
	log     *slog.Logger
	metrics *Metrics
}

func NewClearanceJobExpiryReconciler(repo ClearanceJobExpiryRepository, logger *slog.Logger, metrics *Metrics) *ClearanceJobExpiryReconciler {
	if logger == nil {
		logger = slog.Default()
	}
	if metrics == nil {
		metrics = &Metrics{}
	}
	return &ClearanceJobExpiryReconciler{repo: repo, log: logger, metrics: metrics}
}

func (r *ClearanceJobExpiryReconciler) Reconcile(ctx context.Context, now time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.repo == nil {
		return fmt.Errorf("task expiry repository is nil")
	}
	r.metrics.RecordRun()
	items, err := r.repo.ExpiringClearanceJobs(ctx, now, 100)
	if err != nil {
		r.metrics.RecordFailure()
		return err
	}
	r.metrics.RecordDue(len(items))
	for _, item := range items {
		r.log.Warn("task is near expiry", "clearance_job_id", item.ID, "task_code", item.TaskCode, "expires_at", item.ExpiresAt)
	}
	return nil
}
