package integration

import (
	"errors"
	"testing"
	"time"

	"ashfall-corridor-control/internal/domain"
	"ashfall-corridor-control/internal/repository"
	"ashfall-corridor-control/internal/service"
)

func TestAshAdvisoryProgressCountsEachVolcanicStationRequirementOnce(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	airspace_coordinator := insertAirspaceCoordinator(t, ctx, pool, "volcanic_station_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	ash_advisory, err := svc.CreateAshAdvisory(ctx, service.RequestMeta{RequestID: "progress"}, service.CreateAshAdvisoryRequest{
		Code: "PROGRESS", Name: "Progress", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: airspace_coordinator,
		VolcanicStations: []repository.VolcanicStationInput{{Code: "P-1", AirspaceLane: "A", RequiredSuccesses: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	repo := repository.NewPostgres(pool)
	for _, code := range []string{"P-S1", "P-S2"} {
		if _, err := repo.CreateClearanceJob(ctx, repository.ClearanceJobInput{AshAdvisoryID: ash_advisory.AshAdvisory.ID, VolcanicStationID: ash_advisory.VolcanicStationIDs[0], TaskCode: code, ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	progress, err := repo.AshAdvisoryProgress(ctx, ash_advisory.AshAdvisory.ID)
	if err != nil {
		t.Fatal(err)
	}
	if progress.VolcanicStations != 1 || progress.Required != 2 {
		t.Fatalf("progress=%+v", progress)
	}
}

func TestComplianceReportContainsOnlyItsAshAdvisoryClearanceJobs(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	airspace_coordinator := insertAirspaceCoordinator(t, ctx, pool, "volcanic_station_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	create := func(code string) service.CreateAshAdvisoryResponse {
		ash_advisory, err := svc.CreateAshAdvisory(ctx, service.RequestMeta{RequestID: code}, service.CreateAshAdvisoryRequest{
			Code: code, Name: code, Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: airspace_coordinator,
			VolcanicStations: []repository.VolcanicStationInput{{Code: code + "-MANAGED_DEVICE", AirspaceLane: "A", RequiredSuccesses: 1}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return ash_advisory
	}
	first, second := create("REPORT-A"), create("REPORT-B")
	repo := repository.NewPostgres(pool)
	for _, item := range []struct{ ash_advisory, volcanic_station, code string }{{first.AshAdvisory.ID, first.VolcanicStationIDs[0], "REPORT-S1"}, {second.AshAdvisory.ID, second.VolcanicStationIDs[0], "REPORT-S2"}} {
		if _, err := repo.CreateClearanceJob(ctx, repository.ClearanceJobInput{AshAdvisoryID: item.ash_advisory, VolcanicStationID: item.volcanic_station, TaskCode: item.code, ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	report, err := repo.ComplianceReport(ctx, first.AshAdvisory.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Expiring) != 1 || report.Expiring[0].AshAdvisoryID != first.AshAdvisory.ID {
		t.Fatalf("expiring=%+v", report.Expiring)
	}
}

func TestFlightWindowRejectsClearanceJobsThatAreNotReadyForInProgress(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	airspace_coordinator := insertAirspaceCoordinator(t, ctx, pool, "volcanic_station_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	ash_advisory, err := svc.CreateAshAdvisory(ctx, service.RequestMeta{RequestID: "flight_window"}, service.CreateAshAdvisoryRequest{
		Code: "ROUND-READY", Name: "FlightWindow", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: airspace_coordinator,
		VolcanicStations: []repository.VolcanicStationInput{{Code: "B-1", AirspaceLane: "A", RequiredSuccesses: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateClearanceJob(ctx, service.RequestMeta{RequestID: "task"}, repository.ClearanceJobInput{AshAdvisoryID: ash_advisory.AshAdvisory.ID, VolcanicStationID: ash_advisory.VolcanicStationIDs[0], TaskCode: "B-S1", ExpiresAt: now.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.CreateFlightWindow(ctx, service.RequestMeta{RequestID: "flight_window-create"}, repository.FlightWindowInput{Code: "B-1", Method: "daily-volcanic_station", Capacity: 1}, []string{task.ID})
	if !errors.Is(err, domain.ErrInvalidTransition) {
		t.Fatalf("err=%v", err)
	}
	var flight_windows int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM flight_windows WHERE code='B-1'`).Scan(&flight_windows); err != nil {
		t.Fatal(err)
	}
	if flight_windows != 0 {
		t.Fatalf("partial flight_window count=%d", flight_windows)
	}
}

func TestFlightWindowAndAssignmentRejectSkippedStates(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	repo := repository.NewPostgres(pool)
	flight_windowID, err := repo.CreateFlightWindow(ctx, repository.FlightWindowInput{Code: "STATE-B", Method: "daily-volcanic_station", Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.CompleteFlightWindow(ctx, flight_windowID, 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("flight_window err=%v", err)
	}
	airspace_coordinator := insertAirspaceCoordinator(t, ctx, pool, "volcanic_station_operator")
	svc := service.New(repo)
	now := time.Now().UTC()
	ash_advisory, err := svc.CreateAshAdvisory(ctx, service.RequestMeta{RequestID: "assignment"}, service.CreateAshAdvisoryRequest{
		Code: "ASSIGN-STATE", Name: "Assignment", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: airspace_coordinator,
		VolcanicStations: []repository.VolcanicStationInput{{Code: "A-1", AirspaceLane: "A", RequiredSuccesses: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	assignment := repository.NewAssignment(ash_advisory.AshAdvisory.ID, ash_advisory.VolcanicStationIDs[0], airspace_coordinator, now, now.Add(time.Hour))
	if err := repo.CreateAssignment(ctx, assignment); err != nil {
		t.Fatal(err)
	}
	if err := repo.AdvanceAssignment(ctx, assignment.ID, "completed", 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("assignment err=%v", err)
	}
}

func TestClearanceJobRejectsVolcanicStationFromAnotherAshAdvisory(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	airspace_coordinator := insertAirspaceCoordinator(t, ctx, pool, "volcanic_station_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	create := func(code string) service.CreateAshAdvisoryResponse {
		ash_advisory, err := svc.CreateAshAdvisory(ctx, service.RequestMeta{RequestID: code}, service.CreateAshAdvisoryRequest{
			Code: code, Name: code, Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: airspace_coordinator,
			VolcanicStations: []repository.VolcanicStationInput{{Code: code + "-MANAGED_DEVICE", AirspaceLane: "A", RequiredSuccesses: 1}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return ash_advisory
	}
	first := create("PLAN-A")
	second := create("PLAN-B")
	_, err := svc.CreateClearanceJob(ctx, service.RequestMeta{RequestID: "mismatch"}, repository.ClearanceJobInput{
		AshAdvisoryID: first.AshAdvisory.ID, VolcanicStationID: second.VolcanicStationIDs[0], TaskCode: "MISMATCH-01", ExpiresAt: now.Add(time.Hour),
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM clearance_jobs WHERE task_code='MISMATCH-01'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("mismatched task persisted: %d", count)
	}
}

func TestExpiredClearanceJobReconciliationWritesAudit(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	airspace_coordinator := insertAirspaceCoordinator(t, ctx, pool, "volcanic_station_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	ash_advisory, err := svc.CreateAshAdvisory(ctx, service.RequestMeta{RequestID: "expiry-ash_advisory"}, service.CreateAshAdvisoryRequest{
		Code: "EXPIRY-PLAN", Name: "Expiry", Timezone: "UTC", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), CreatedBy: airspace_coordinator,
		VolcanicStations: []repository.VolcanicStationInput{{Code: "EXPIRY-MANAGED_DEVICE", AirspaceLane: "A", RequiredSuccesses: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var taskID string
	if err := pool.QueryRow(ctx, `INSERT INTO clearance_jobs(id,ash_advisory_id,volcanic_station_id,task_code,status,expires_at,version) VALUES (gen_random_uuid(),$1,$2,'EXPIRED-01','queued',$3,1) RETURNING id`, ash_advisory.AshAdvisory.ID, ash_advisory.VolcanicStationIDs[0], now.Add(-time.Minute)).Scan(&taskID); err != nil {
		t.Fatal(err)
	}
	result, err := svc.MarkExpiredClearanceJobs(ctx, now, 10)
	if err != nil {
		t.Fatal(err)
	}
	if result.Marked != 1 || result.Failed != 0 {
		t.Fatalf("result=%+v", result)
	}
	var status string
	var audits int
	if err := pool.QueryRow(ctx, `SELECT status FROM clearance_jobs WHERE id=$1`, taskID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE object_id=$1 AND action='expire'`, taskID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.ClearanceJobRejected) || audits != 1 {
		t.Fatalf("status=%s audits=%d", status, audits)
	}
}
