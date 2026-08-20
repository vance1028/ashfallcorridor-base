package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"ashfall-corridor-control/internal/repository"
)

type cancellationRepository struct {
	repository.Repository
}

func (cancellationRepository) DueAshIncidents(ctx context.Context, _ time.Time, _ int) ([]repository.AshIncidentInput, error) {
	return nil, ctx.Err()
}

func (cancellationRepository) DueAshIncidentsDetached(context.Context, time.Time, int) ([]repository.AshIncidentInput, error) {
	return nil, nil
}

func TestDueAshIncidentQueryPreservesCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := New(cancellationRepository{}).DueAshIncidents(ctx, time.Now().UTC(), 10)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error=%v", err)
	}
}
