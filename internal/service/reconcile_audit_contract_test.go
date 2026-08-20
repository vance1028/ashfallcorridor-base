package service

import (
	"context"
	"testing"
	"time"

	"ashfall-corridor-control/internal/repository"
)

type reconcileAuditRepository struct {
	repository.Repository
	audited   bool
	unaudited bool
}

func (r *reconcileAuditRepository) MarkExpiredClearanceJobs(context.Context, time.Time, int) (repository.ReconcileResult, error) {
	r.audited = true
	return repository.ReconcileResult{Scanned: 1, Marked: 1}, nil
}

func (r *reconcileAuditRepository) MarkExpiredClearanceJobsWithoutAudit(context.Context, time.Time, int) (repository.ReconcileResult, error) {
	r.unaudited = true
	return repository.ReconcileResult{Scanned: 1, Marked: 1}, nil
}

func TestExpiredClearanceJobReconciliationUsesAuditedWrite(t *testing.T) {
	repo := &reconcileAuditRepository{}
	result, err := New(repo).MarkExpiredClearanceJobs(t.Context(), time.Now().UTC(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if result.Marked != 1 || !repo.audited || repo.unaudited {
		t.Fatalf("result=%+v audited=%v unaudited=%v", result, repo.audited, repo.unaudited)
	}
}
