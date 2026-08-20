package domain

import "testing"

func TestPlumeReportRecordingRequiresInstallationOperatorRole(t *testing.T) {
	tests := []struct {
		role    AirspaceCoordinatorRole
		allowed bool
	}{
		{role: RoleVolcanicStationOperator, allowed: false},
		{role: RoleQualityReviewer, allowed: false},
		{role: RoleInstallationOperator, allowed: true},
		{role: RoleSafetySupervisor, allowed: true},
	}
	for _, test := range tests {
		airspace_coordinator := AirspaceCoordinator{ID: "airspace_coordinator", Name: "AirspaceCoordinator", Role: test.role}
		if actual := airspace_coordinator.CanRecordPlumeReport(); actual != test.allowed {
			t.Fatalf("role=%s allowed=%v", test.role, actual)
		}
	}
}
