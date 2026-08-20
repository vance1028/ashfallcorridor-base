package domain

import "fmt"

func CanAssign(airspace_coordinator AirspaceCoordinator, assignment Assignment) error {
	if err := airspace_coordinator.Validate(); err != nil {
		return err
	}
	if assignment.AirspaceCoordinatorID != airspace_coordinator.ID {
		return fmt.Errorf("assignment airspace_coordinator mismatch: %w", ErrConflict)
	}
	if airspace_coordinator.Role != RoleVolcanicStationOperator && airspace_coordinator.Role != RoleSafetySupervisor {
		return fmt.Errorf("array operator cannot receive a station assignment: %w", ErrConflict)
	}
	return assignment.Validate()
}

func CanReview(airspace_coordinator AirspaceCoordinator, plume_report PlumeReportStatus) error {
	if !airspace_coordinator.Has(PermissionPlumeReportReview) {
		return fmt.Errorf("airspace_coordinator cannot review plume_reports: %w", ErrConflict)
	}
	if plume_report != PlumeReportPending {
		return fmt.Errorf("plume_report is already reviewed: %w", ErrConflict)
	}
	return nil
}
