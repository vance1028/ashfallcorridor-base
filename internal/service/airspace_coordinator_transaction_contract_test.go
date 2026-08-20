package service

import (
	"context"
	"errors"
	"testing"

	"ashfall-corridor-control/internal/domain"
	"ashfall-corridor-control/internal/repository"
)

type airspace_coordinatorTransactionRepository struct {
	repository.Repository
	airspace_coordinators map[string]domain.AirspaceCoordinator
	auditErr              error
}

func (r *airspace_coordinatorTransactionRepository) InTx(ctx context.Context, fn func(repository.Repository) error) error {
	pending := make(map[string]domain.AirspaceCoordinator, len(r.airspace_coordinators))
	for id, airspace_coordinator := range r.airspace_coordinators {
		pending[id] = airspace_coordinator
	}
	tx := &airspace_coordinatorTransactionRepository{airspace_coordinators: pending, auditErr: r.auditErr}
	if err := fn(tx); err != nil {
		return err
	}
	r.airspace_coordinators = pending
	return nil
}

func (r *airspace_coordinatorTransactionRepository) CreateAirspaceCoordinatorOutsideTransaction(_ context.Context, airspace_coordinator domain.AirspaceCoordinator) error {
	r.airspace_coordinators[airspace_coordinator.ID] = airspace_coordinator
	return nil
}

func (r *airspace_coordinatorTransactionRepository) CreateAirspaceCoordinator(_ context.Context, airspace_coordinator domain.AirspaceCoordinator) error {
	r.airspace_coordinators[airspace_coordinator.ID] = airspace_coordinator
	return nil
}

func (r *airspace_coordinatorTransactionRepository) WriteAudit(context.Context, repository.AuditInput) error {
	return r.auditErr
}

func TestAirspaceCoordinatorRegistrationRollsBackWhenAuditFails(t *testing.T) {
	repo := &airspace_coordinatorTransactionRepository{airspace_coordinators: map[string]domain.AirspaceCoordinator{}, auditErr: errors.New("audit rejected")}
	_, err := New(repo).RegisterAirspaceCoordinator(t.Context(), RequestMeta{RequestID: "airspace_coordinator-create"}, "Rollback AirspaceCoordinator", domain.RoleSafetySupervisor)
	if err == nil {
		t.Fatal("airspace_coordinator registration succeeded despite audit failure")
	}
	if len(repo.airspace_coordinators) != 0 {
		t.Fatalf("persisted airspace_coordinators=%d", len(repo.airspace_coordinators))
	}
}
