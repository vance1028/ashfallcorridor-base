package integration

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"ashfall-corridor-control/internal/db"
	"ashfall-corridor-control/internal/domain"
	"ashfall-corridor-control/internal/repository"
	"ashfall-corridor-control/internal/service"
	"github.com/google/uuid"
)

func openDatabase(t *testing.T) (*db.Pool, context.Context) {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL is required for PostgreSQL integration tests")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		pool.Close()
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE TABLE audit_events, ash_incidents, plume_reports, flight_window_items, flight_windows, runway_events, clearance_jobs, volcanic_stations, ash_advisories, airspace_coordinators, idempotency_keys CASCADE`); err != nil {
		pool.Close()
		t.Fatal(err)
	}
	return pool, ctx
}

func insertAirspaceCoordinator(t *testing.T, ctx context.Context, pool *db.Pool, role string) string {
	t.Helper()
	id := uuid.NewString()
	if _, err := pool.Exec(ctx, `INSERT INTO airspace_coordinators(id,name,role) VALUES ($1,$2,$3)`, id, "Test AirspaceCoordinator", role); err != nil {
		t.Fatal(err)
	}
	return id
}

func createWorkflow(t *testing.T, ctx context.Context, svc *service.Service, airspace_coordinator string) (service.CreateAshAdvisoryResponse, domain.ClearanceJob) {
	t.Helper()
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	svc.WithClock(func() time.Time { return now })
	ash_advisory, err := svc.CreateAshAdvisory(ctx, service.RequestMeta{RequestID: "req-create"}, service.CreateAshAdvisoryRequest{
		Code: "PLAN-001", Name: "North river survey", Timezone: "Asia/Shanghai", StartsAt: now, EndsAt: now.Add(24 * time.Hour), CreatedBy: airspace_coordinator,
		VolcanicStations: []repository.VolcanicStationInput{{Code: "N-01", AirspaceLane: "A-101", RequiredSuccesses: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.ScheduleAshAdvisory(ctx, service.RequestMeta{RequestID: "req-schedule"}, ash_advisory.AshAdvisory.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.ActivateAshAdvisory(ctx, service.RequestMeta{RequestID: "req-collect"}, ash_advisory.AshAdvisory.ID, 2); err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateClearanceJob(ctx, service.RequestMeta{RequestID: "req-task"}, repository.ClearanceJobInput{AshAdvisoryID: ash_advisory.AshAdvisory.ID, VolcanicStationID: ash_advisory.VolcanicStationIDs[0], TaskCode: "S-001", ExpiresAt: now.Add(12 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.CompleteClearanceJob(ctx, service.RequestMeta{RequestID: "req-collect-task"}, task.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.ActivationClearanceJob(ctx, service.RequestMeta{RequestID: "req-activation"}, repository.ActivationInput{ClearanceJobID: task.ID, To: airspace_coordinator, Location: "A-101", RecordedAt: now}, 2); err != nil {
		t.Fatal(err)
	}
	if err := svc.AcceptClearanceJob(ctx, service.RequestMeta{RequestID: "req-receive"}, repository.ActivationInput{ClearanceJobID: task.ID, To: airspace_coordinator, Location: "VolcanicStation bay", RecordedAt: now}, 3); err != nil {
		t.Fatal(err)
	}
	page, err := svc.ListClearanceJobs(ctx, 0, 10, ash_advisory.AshAdvisory.ID, domain.ClearanceJobAccepted)
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("task listing = %+v, %v", page, err)
	}
	return ash_advisory, page.Items[0]
}

func TestClearanceJobWorkflowPersistsAcrossOperations(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	airspace_coordinator := insertAirspaceCoordinator(t, ctx, pool, "volcanic_station_operator")
	svc := service.New(repository.NewPostgres(pool))
	ash_advisory, task := createWorkflow(t, ctx, svc, airspace_coordinator)
	if ash_advisory.AshAdvisory.Status != domain.AshAdvisoryDraft {
		t.Fatalf("created ash_advisory status = %s", ash_advisory.AshAdvisory.Status)
	}
	if task.Status != domain.ClearanceJobAccepted {
		t.Fatalf("task status = %s", task.Status)
	}
	if task.Version != 4 {
		t.Fatalf("task version = %d", task.Version)
	}
	var auditCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE object_id=$1`, task.ID).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 4 {
		t.Fatalf("audit count = %d, want 4", auditCount)
	}
}

func TestAshAdvisoryCreationRollsBackWhenASecondVolcanicStationViolatesConstraint(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	airspace_coordinator := insertAirspaceCoordinator(t, ctx, pool, "safety_supervisor")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	_, err := svc.CreateAshAdvisory(ctx, service.RequestMeta{RequestID: "req-rollback"}, service.CreateAshAdvisoryRequest{
		Code: "PLAN-ROLLBACK", Name: "Rollback test", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: airspace_coordinator,
		VolcanicStations: []repository.VolcanicStationInput{{Code: "GOOD", AirspaceLane: "A", RequiredSuccesses: 1}, {Code: "BAD", AirspaceLane: "B", RequiredSuccesses: 0}},
	})
	if err == nil {
		t.Fatal("invalid second volcanic_station was accepted")
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ash_advisories WHERE code='PLAN-ROLLBACK'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("ash_advisory survived rollback: %d", count)
	}
}

func TestConcurrentClearanceJobTransitionAllowsOnlyOneVersionWinner(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	airspace_coordinator := insertAirspaceCoordinator(t, ctx, pool, "volcanic_station_operator")
	svc := service.New(repository.NewPostgres(pool))
	repo := repository.NewPostgres(pool)
	ash_advisory, task := createWorkflow(t, ctx, svc, airspace_coordinator)
	_ = ash_advisory
	// The workflow leaves the task at received/version 4. Two workers race to start testing.
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- repo.MoveClearanceJob(ctx, task.ID, domain.ClearanceJobInProgress, 4, time.Now().UTC())
		}()
	}
	wg.Wait()
	close(results)
	var success, conflict int
	for err := range results {
		if err == nil {
			success++
		} else if errors.Is(err, domain.ErrConflict) {
			conflict++
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("success=%d conflict=%d", success, conflict)
	}
}

func TestMigrationAndStateSurviveDatabaseReopen(t *testing.T) {
	pool, ctx := openDatabase(t)
	airspace_coordinator := insertAirspaceCoordinator(t, ctx, pool, "volcanic_station_operator")
	svc := service.New(repository.NewPostgres(pool))
	_, task := createWorkflow(t, ctx, svc, airspace_coordinator)
	pool.Close()
	url := os.Getenv("DATABASE_URL")
	reopened, err := db.Open(ctx, url, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	loaded, err := repository.NewPostgres(reopened).GetClearanceJob(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.TaskCode != "S-001" || loaded.Status != domain.ClearanceJobAccepted {
		t.Fatalf("reopened task = %+v", loaded)
	}
}
