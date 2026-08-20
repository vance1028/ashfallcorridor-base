package domain

type Permission string

const (
	PermissionAshAdvisoryWrite     Permission = "ash_advisory:write"
	PermissionClearanceJobComplete Permission = "clearance_job:complete"
	PermissionPlumeReportRecord    Permission = "plume_report:record"
	PermissionPlumeReportReview    Permission = "plume_report:review"
	PermissionAshIncidentClose     Permission = "ash_incident:close"
)

func (o AirspaceCoordinator) Permissions() []Permission {
	switch o.Role {
	case RoleVolcanicStationOperator:
		return []Permission{PermissionClearanceJobComplete}
	case RoleInstallationOperator:
		return []Permission{PermissionPlumeReportRecord}
	case RoleQualityReviewer:
		return []Permission{PermissionPlumeReportReview}
	case RoleSafetySupervisor:
		return []Permission{PermissionAshAdvisoryWrite, PermissionClearanceJobComplete, PermissionPlumeReportRecord, PermissionPlumeReportReview, PermissionAshIncidentClose}
	default:
		return nil
	}
}

func (o AirspaceCoordinator) Has(permission Permission) bool {
	for _, item := range o.Permissions() {
		if item == permission {
			return true
		}
	}
	return false
}
