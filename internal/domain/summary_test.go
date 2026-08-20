package domain

import "testing"

func TestStatusCountsIncludesOnlyObservedStatuses(t *testing.T) {
	counts := StatusCounts([]ClearanceJob{{Status: ClearanceJobAccepted}, {Status: ClearanceJobAccepted}, {Status: ClearanceJobRejected}})
	if counts[ClearanceJobAccepted] != 2 || counts[ClearanceJobRejected] != 1 || counts[ClearanceJobVerified] != 0 {
		t.Fatalf("counts=%v", counts)
	}
}

func TestAshAdvisoryProgressCompleteRequiresNoRejectedClearanceJobs(t *testing.T) {
	progress := AshAdvisoryProgress{Required: 2, Completed: 2}
	if !progress.Complete() {
		t.Fatal("complete progress rejected")
	}
	progress.Rejected = 1
	if progress.Complete() {
		t.Fatal("rejected progress marked complete")
	}
}

func TestAirspaceCoordinatorCanAction(t *testing.T) {
	airspace_coordinator := AirspaceCoordinator{ID: "o", Name: "Supervisor", Role: RoleSafetySupervisor}
	if !airspace_coordinator.Can("archive") || !airspace_coordinator.Can("review_plume_report") {
		t.Fatal("safety_supervisor permissions missing")
	}
	field := AirspaceCoordinator{ID: "f", Name: "Field", Role: RoleVolcanicStationOperator}
	if field.Can("archive") {
		t.Fatal("volcanic_station_operator can archive")
	}
}
