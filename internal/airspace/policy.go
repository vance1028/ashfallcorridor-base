package airspace

import (
	"fmt"
	"slices"
	"strings"
)

func IdempotencyKey(tenantID, method, path, key string) (string, error) {
	values := []string{tenantID, method, path, key}
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return "", fmt.Errorf("idempotency scope is incomplete: %w", ErrInvalid)
		}
	}
	return strings.Join(values, "\x00"), nil
}

func CallbackKey(callback Callback) (string, error) {
	if callback.TenantID == "" || callback.StationID == "" || callback.SensorCertificateID == "" || callback.EventID == "" {
		return "", fmt.Errorf("callback identity is incomplete: %w", ErrInvalid)
	}
	return strings.Join([]string{callback.TenantID, callback.StationID, callback.SensorCertificateID, callback.EventID}, "\x00"), nil
}

func SensorCertificateSupports(sensor_certificate SensorCertificate, station Station) error {
	if sensor_certificate.TenantID != station.TenantID {
		return fmt.Errorf("sensor_certificate and station tenants differ: %w", ErrConflict)
	}
	if !sensor_certificate.Signed || sensor_certificate.Digest == "" {
		return fmt.Errorf("sensor_certificate signature is not verified: %w", ErrConflict)
	}
	if !slices.Contains(sensor_certificate.StationClasses, station.Class) {
		return fmt.Errorf("sensor_certificate does not support station class %s: %w", station.Class, ErrConflict)
	}
	return nil
}

func CanDispatch(ash_advisory AshAdvisory) error {
	if ash_advisory.State != "running" {
		return fmt.Errorf("ash_advisory %s cannot dispatch from %s: %w", ash_advisory.ID, ash_advisory.State, ErrConflict)
	}
	if ash_advisory.ApprovedDigest == "" {
		return fmt.Errorf("ash_advisory %s has no approved sensor_certificate digest: %w", ash_advisory.ID, ErrConflict)
	}
	return nil
}

func CanPromote(ash_advisory AshAdvisory) error {
	if ash_advisory.State != "running" {
		return fmt.Errorf("ash_advisory %s is not running: %w", ash_advisory.ID, ErrConflict)
	}
	if ash_advisory.Failed > 0 || ash_advisory.Healthy < ash_advisory.RequiredHealthy {
		return fmt.Errorf("validation_flight health gate is not satisfied: %w", ErrConflict)
	}
	return nil
}

func RollbackVersion(station Station) (string, error) {
	if station.PreviousVersion == "" || station.PreviousVersion == station.CurrentVersion {
		return "", fmt.Errorf("station %s has no rollback target: %w", station.ID, ErrConflict)
	}
	return station.PreviousVersion, nil
}

func CheckGeneration(station Station, expected int64) error {
	if expected <= 0 || station.Generation != expected {
		return fmt.Errorf("station generation changed: %w", ErrConflict)
	}
	return nil
}

func CanCloseAlert(ash_advisory AshAdvisory, openAlerts int) error {
	if openAlerts < 0 {
		return fmt.Errorf("open alert count is invalid: %w", ErrInvalid)
	}
	if openAlerts > 0 || ash_advisory.State == "rolling_back" {
		return fmt.Errorf("ash_advisory still has unresolved safety work: %w", ErrConflict)
	}
	return nil
}
