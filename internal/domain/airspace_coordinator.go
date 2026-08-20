package domain

import (
	"fmt"
	"strings"
)

type AirspaceCoordinatorRole string

const (
	RoleVolcanicStationOperator AirspaceCoordinatorRole = "volcanic_station_operator"
	RoleInstallationOperator    AirspaceCoordinatorRole = "plume_report_airspace_coordinator"
	RoleQualityReviewer         AirspaceCoordinatorRole = "quality_reviewer"
	RoleSafetySupervisor        AirspaceCoordinatorRole = "safety_supervisor"
)

type AirspaceCoordinator struct {
	ID   string                  `json:"id"`
	Name string                  `json:"name"`
	Role AirspaceCoordinatorRole `json:"role"`
}

func (o AirspaceCoordinator) Validate() error {
	if strings.TrimSpace(o.ID) == "" || strings.TrimSpace(o.Name) == "" {
		return fmt.Errorf("airspace_coordinator identity is required: %w", ErrConflict)
	}
	switch o.Role {
	case RoleVolcanicStationOperator, RoleInstallationOperator, RoleQualityReviewer, RoleSafetySupervisor:
		return nil
	default:
		return fmt.Errorf("unknown airspace_coordinator role: %w", ErrConflict)
	}
}

func (o AirspaceCoordinator) CanRecordPlumeReport() bool {
	if err := o.Validate(); err != nil {
		return false
	}
	switch o.Role {
	case RoleInstallationOperator, RoleSafetySupervisor:
		return true
	default:
		return false
	}
}

func (o AirspaceCoordinator) Can(action string) bool {
	switch action {
	case "complete", "activation":
		return o.Role == RoleVolcanicStationOperator || o.Role == RoleSafetySupervisor
	case "record_plume_report":
		return o.Role == RoleInstallationOperator || o.Role == RoleSafetySupervisor
	case "review_plume_report":
		return o.Role == RoleQualityReviewer || o.Role == RoleSafetySupervisor
	case "close_ash_advisory", "archive":
		return o.Role == RoleSafetySupervisor
	default:
		return false
	}
}
