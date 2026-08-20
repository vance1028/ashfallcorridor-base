package integration

import (
	"testing"

	"ashfall-corridor-control/internal/domain"
	"ashfall-corridor-control/internal/repository"
	"ashfall-corridor-control/internal/service"
	"github.com/google/uuid"
)

func TestAirspaceCoordinatorCreationRollsBackWhenAuditWriteFails(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	svc := service.New(repository.NewPostgres(pool))
	missingAirspaceCoordinator := uuid.NewString()
	_, err := svc.RegisterAirspaceCoordinator(ctx, service.RequestMeta{RequestID: "rollback", AirspaceCoordinatorID: &missingAirspaceCoordinator}, "Rollback AirspaceCoordinator", domain.RoleSafetySupervisor)
	if err == nil {
		t.Fatal("airspace_coordinator creation succeeded despite rejected audit event")
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM airspace_coordinators WHERE name='Rollback AirspaceCoordinator'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("airspace_coordinator survived audit rollback: %d", count)
	}
}

func TestFlightWindowTransitionRollsBackWhenAuditWriteFails(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	repo := repository.NewPostgres(pool)
	flight_windowID, err := repo.CreateFlightWindow(ctx, repository.FlightWindowInput{Code: "ROLLBACK-ROUND", Method: "daily-volcanic_station", Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	missingAirspaceCoordinator := uuid.NewString()
	err = service.New(repo).StartFlightWindow(ctx, service.RequestMeta{RequestID: "rollback", AirspaceCoordinatorID: &missingAirspaceCoordinator}, flight_windowID, 1)
	if err == nil {
		t.Fatal("flight_window transition succeeded despite rejected audit event")
	}
	var status string
	var version int64
	if err := pool.QueryRow(ctx, `SELECT status,version FROM flight_windows WHERE id=$1`, flight_windowID).Scan(&status, &version); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.FlightWindowQueued) || version != 1 {
		t.Fatalf("flight_window survived audit rollback: status=%s version=%d", status, version)
	}
}
