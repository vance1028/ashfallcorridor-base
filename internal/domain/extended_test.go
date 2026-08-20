package domain

import (
	"errors"
	"testing"
	"time"
)

func TestAirspaceCoordinatorRolesAndPermissions(t *testing.T) {
	cases := []struct {
		role       AirspaceCoordinatorRole
		permission Permission
		want       bool
	}{
		{RoleVolcanicStationOperator, PermissionClearanceJobComplete, true},
		{RoleVolcanicStationOperator, PermissionPlumeReportReview, false},
		{RoleInstallationOperator, PermissionPlumeReportRecord, true},
		{RoleQualityReviewer, PermissionPlumeReportReview, true},
		{RoleSafetySupervisor, PermissionAshIncidentClose, true},
	}
	for _, tc := range cases {
		airspace_coordinator := AirspaceCoordinator{ID: "op", Name: "AirspaceCoordinator", Role: tc.role}
		if got := airspace_coordinator.Has(tc.permission); got != tc.want {
			t.Errorf("role=%s permission=%s got=%v want=%v", tc.role, tc.permission, got, tc.want)
		}
	}
}

func TestAirspaceCoordinatorValidationRejectsUnknownRole(t *testing.T) {
	if err := (AirspaceCoordinator{ID: "op", Name: "AirspaceCoordinator", Role: "unknown"}).Validate(); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestAssignmentLifecycle(t *testing.T) {
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	a := Assignment{ID: "a", AshAdvisoryID: "p", VolcanicStationID: "s", AirspaceCoordinatorID: "o", StartsAt: start, EndsAt: start.Add(time.Hour), Status: "queued"}
	if err := a.Validate(); err != nil {
		t.Fatal(err)
	}
	if !a.CanMoveTo("active") || a.CanMoveTo("completed") {
		t.Fatal("assignment transition graph is wrong")
	}
	if a.ActiveAt(start) {
		t.Fatal("queued assignment is not active")
	}
	a.Status = "active"
	if !a.ActiveAt(start.Add(time.Minute)) {
		t.Fatal("active assignment not active in window")
	}
	if a.ActiveAt(start.Add(time.Hour)) {
		t.Fatal("end boundary should be inactive")
	}
}

func TestClearanceJobFilterAndSearch(t *testing.T) {
	clearance_jobs := []ClearanceJob{
		{ID: "2", AshAdvisoryID: "p", TaskCode: "S-002", Status: ClearanceJobAccepted, ExpiresAt: time.Date(2026, 8, 20, 0, 0, 0, 0, time.UTC)},
		{ID: "1", AshAdvisoryID: "p", TaskCode: "S-001", Status: ClearanceJobCompleted, ExpiresAt: time.Date(2026, 8, 19, 0, 0, 0, 0, time.UTC)},
		{ID: "3", AshAdvisoryID: "q", TaskCode: "S-003", Status: ClearanceJobAccepted, ExpiresAt: time.Date(2026, 8, 18, 0, 0, 0, 0, time.UTC)},
	}
	request := SearchRequest{Filter: ClearanceJobFilter{AshAdvisoryID: " p ", Search: "002"}, Sort: SortExpiry, Limit: 10}
	items := SearchClearanceJobs(clearance_jobs, request)
	if len(items) != 1 || items[0].ID != "2" {
		t.Fatalf("search result = %+v", items)
	}
	if !(ClearanceJobFilter{Status: ClearanceJobAccepted}).Matches(clearance_jobs[0]) {
		t.Fatal("status filter did not match")
	}
}

func TestBulkValidationDetectsDuplicateAndExpiredInput(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	valid := []ClearanceJobRequest{{AshAdvisoryID: "p", VolcanicStationID: "s", TaskCode: "S-1", ExpiresAt: now.Add(time.Hour)}}
	if err := ValidateBulkRequests(valid, now); err != nil {
		t.Fatal(err)
	}
	duplicate := append(valid, valid[0])
	if err := ValidateBulkRequests(duplicate, now); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate error = %v", err)
	}
	expired := []ClearanceJobRequest{{AshAdvisoryID: "p", VolcanicStationID: "s", TaskCode: "S-2", ExpiresAt: now.Add(-time.Second)}}
	if err := ValidateBulkRequests(expired, now); !errors.Is(err, ErrExpired) {
		t.Fatalf("expired error = %v", err)
	}
}

func TestStateMachinesReachExpectedStates(t *testing.T) {
	ash_advisoryStates := DefaultAshAdvisoryMachine().Reachable("draft")
	if len(ash_advisoryStates) != 4 {
		t.Fatalf("ash_advisory states = %v", ash_advisoryStates)
	}
	if err := DefaultClearanceJobMachine().ValidatePath([]string{"queued", "completed", "activation_pending", "accepted", "in_progress", "rejected", "archived"}); err != nil {
		t.Fatal(err)
	}
	if err := DefaultFlightWindowMachine().ValidatePath([]string{"queued", "completed"}); err == nil {
		t.Fatal("invalid flight_window path accepted")
	}
}

func TestConstraintSetAndRedaction(t *testing.T) {
	if err := (ConstraintSet{MaxClearanceJobsPerFlightWindow: 2, MinimumRemainingTTL: time.Hour}).Validate(); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	task := ClearanceJob{Status: ClearanceJobAccepted, ExpiresAt: now.Add(2 * time.Hour)}
	if !(ConstraintSet{MaxClearanceJobsPerFlightWindow: 2, MinimumRemainingTTL: time.Hour}).AllowsClearanceJob(task, now) {
		t.Fatal("valid task rejected")
	}
	if RedactTaskCode("S-1234") != "S-**34" {
		t.Fatalf("redaction mismatch")
	}
	if RedactAirspaceLane("North Gate") != "N***e" {
		t.Fatalf("airspace_lane redaction mismatch")
	}
}

func TestValidationHelpers(t *testing.T) {
	if err := ValidateBusinessCode("PLAN-001"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateBusinessCode("bad code"); !errors.Is(err, ErrConflict) {
		t.Fatalf("code error = %v", err)
	}
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	if err := ValidateUTCWindow(start, start.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := ValidatePositiveVersion(0); !errors.Is(err, ErrConflict) {
		t.Fatalf("version error = %v", err)
	}
	if err := ValidatePage(0, 101); !errors.Is(err, ErrConflict) {
		t.Fatalf("page error = %v", err)
	}
	if err := ValidatePlumeReport(1, 2, "mg/L"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateReason("ok"); !errors.Is(err, ErrConflict) {
		t.Fatalf("reason error = %v", err)
	}
}
