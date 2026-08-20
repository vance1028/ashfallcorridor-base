package service

import (
	"context"
	"fmt"
	"time"

	"ashfall-corridor-control/internal/airspace"
)

type VolcanicControl struct {
	store    *airspace.Store
	capacity *airspace.Capacity
	lease    airspace.Lease
}

func NewVolcanicControl(store *airspace.Store) *VolcanicControl {
	if store == nil {
		store = airspace.NewStore()
	}
	return &VolcanicControl{store: store, capacity: airspace.NewCapacity()}
}

func (c *VolcanicControl) Store() *airspace.Store { return c.store }

func (c *VolcanicControl) SaveIdempotentResponse(tenantID, method, path, key string, response []byte) (bool, error) {
	scope, err := airspace.IdempotencyKey(tenantID, method, path, key)
	if err != nil {
		return false, err
	}
	return c.store.SaveIdempotent(scope, response), nil
}

func (c *VolcanicControl) LoadIdempotentResponse(tenantID, method, path, key string) ([]byte, bool, error) {
	scope, err := airspace.IdempotencyKey(tenantID, method, path, key)
	if err != nil {
		return nil, false, err
	}
	value, ok := c.store.Idempotent(scope)
	return value, ok, nil
}

func (c *VolcanicControl) RegisterCallback(callback airspace.Callback) (bool, error) {
	return c.store.RecordCallback(callback)
}

func (c *VolcanicControl) EnrollStation(sensor_certificate airspace.SensorCertificate, station airspace.Station) error {
	if err := airspace.SensorCertificateSupports(sensor_certificate, station); err != nil {
		return err
	}
	if err := c.store.PutSensorCertificate(sensor_certificate); err != nil {
		return err
	}
	return c.store.PutStation(station)
}

func (c *VolcanicControl) ApproveAshAdvisory(ash_advisory airspace.AshAdvisory, sensor_certificate airspace.SensorCertificate) error {
	if ash_advisory.TenantID != sensor_certificate.TenantID || ash_advisory.SensorCertificateID != sensor_certificate.ID || !sensor_certificate.Signed {
		return fmt.Errorf("ash_advisory sensor_certificate approval is invalid: %w", airspace.ErrConflict)
	}
	ash_advisory.ApprovedDigest = sensor_certificate.Digest
	return c.store.PutAshAdvisory(ash_advisory)
}

func (c *VolcanicControl) Dispatch(ash_advisoryID string, expectedVersion int64) error {
	return c.store.UpdateAshAdvisory(ash_advisoryID, expectedVersion, func(ash_advisory *airspace.AshAdvisory) error {
		if err := airspace.CanDispatch(*ash_advisory); err != nil {
			return err
		}
		ash_advisory.State = "dispatching"
		return nil
	})
}

func (c *VolcanicControl) Promote(ash_advisoryID string, expectedVersion int64) error {
	return c.store.UpdateAshAdvisory(ash_advisoryID, expectedVersion, func(ash_advisory *airspace.AshAdvisory) error {
		if err := airspace.CanPromote(*ash_advisory); err != nil {
			return err
		}
		ash_advisory.State = "promoted"
		return nil
	})
}

func (c *VolcanicControl) ReserveLane(tenantID, lane string, limit int) error {
	if tenantID == "" || lane == "" {
		return fmt.Errorf("airspace lane scope is missing: %w", airspace.ErrInvalid)
	}
	return c.capacity.Reserve(tenantID+"\x00"+lane, limit)
}

func (c *VolcanicControl) LaneUsage(tenantID, lane string) int {
	return c.capacity.Used(tenantID + "\x00" + lane)
}

func (c *VolcanicControl) AcquireWorker(owner string, now time.Time, ttl time.Duration) bool {
	return c.lease.Acquire(owner, now, ttl)
}

func (c *VolcanicControl) RenewWorker(owner string, now time.Time, ttl time.Duration) bool {
	return c.lease.Renew(owner, now, ttl)
}

func (c *VolcanicControl) ReleaseWorker(owner string) bool { return c.lease.Release(owner) }

func (c *VolcanicControl) Authenticate(token, tenantID, role string, now time.Time) error {
	session, ok := c.store.Session(token)
	if !ok {
		return fmt.Errorf("session not found: %w", airspace.ErrUnauthorized)
	}
	return airspace.AuthorizeSession(session, tenantID, role, now)
}

func (c *VolcanicControl) ChangeRole(token, nextRole string) error {
	session, ok := c.store.Session(token)
	if !ok {
		return fmt.Errorf("session not found: %w", airspace.ErrUnauthorized)
	}
	next, err := airspace.RotateRole(session, nextRole)
	if err != nil {
		return err
	}
	return c.store.PutSession(next)
}

func (c *VolcanicControl) Logout(token string, now time.Time) bool {
	return c.store.RevokeSession(token, now)
}

func (c *VolcanicControl) Stations(query airspace.Query) airspace.Page[airspace.Station] {
	return c.store.QueryStations(query)
}

func (c *VolcanicControl) RecordAudit(event airspace.Event) error {
	return c.store.AppendEvent(event)
}

func (c *VolcanicControl) RunDownload(ctx context.Context, timeout time.Duration, download func(context.Context) error) error {
	operationCtx, cancel := airspace.DerivedOperationContext(ctx, timeout)
	defer cancel()
	return download(operationCtx)
}

func (c *VolcanicControl) WaitRetry(ctx context.Context, delay time.Duration) error {
	return airspace.WaitBackoff(ctx, delay)
}

func (c *VolcanicControl) SnapshotSensorCertificate(id string) (airspace.SensorCertificate, bool) {
	return c.store.SensorCertificate(id)
}

func (c *VolcanicControl) SnapshotAshAdvisory(id string) (airspace.AshAdvisory, bool) {
	return c.store.AshAdvisory(id)
}

func (c *VolcanicControl) RestoreSensorCertificateLabels(snapshot map[string]string) map[string]string {
	return airspace.RestoreLabels(snapshot)
}

func (c *VolcanicControl) ErrorResponse(err error) (int, string) {
	return airspace.ClassifyError(err)
}

func (c *VolcanicControl) CloseSafetyAlert(ash_advisoryID string, openAlerts int) error {
	ash_advisory, ok := c.store.AshAdvisory(ash_advisoryID)
	if !ok {
		return fmt.Errorf("ash_advisory not found: %w", airspace.ErrConflict)
	}
	return airspace.CanCloseAlert(ash_advisory, openAlerts)
}

func (c *VolcanicControl) RollbackTarget(stationID string, expectedGeneration int64) (string, error) {
	station, ok := c.store.Station(stationID)
	if !ok {
		return "", fmt.Errorf("station not found: %w", airspace.ErrConflict)
	}
	if err := airspace.CheckGeneration(station, expectedGeneration); err != nil {
		return "", err
	}
	return airspace.RollbackVersion(station)
}
