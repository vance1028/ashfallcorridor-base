package service_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"ashfall-corridor-control/internal/airspace"
	"ashfall-corridor-control/internal/service"
)

func newVolcanicControl() (*service.VolcanicControl, *airspace.Store) {
	store := airspace.NewStore()
	return service.NewVolcanicControl(store), store
}

func signedSensorCertificate() airspace.SensorCertificate {
	return airspace.SensorCertificate{ID: "sensor_certificate-1", TenantID: "tenant-a", Version: "2.4.0", Digest: "sha256:verified", StationClasses: []string{"edge-v2"}, Labels: map[string]string{"ring": "validation_flight"}, Signed: true}
}

func TestIdempotencySeparatesTenants(t *testing.T) {
	control, _ := newVolcanicControl()
	if stored, err := control.SaveIdempotentResponse("tenant-a", "POST", "/ash_advisories", "request-7", []byte(`{"id":"a"}`)); err != nil || !stored {
		t.Fatalf("first response stored=%v err=%v", stored, err)
	}
	if stored, err := control.SaveIdempotentResponse("tenant-b", "POST", "/ash_advisories", "request-7", []byte(`{"id":"b"}`)); err != nil || !stored {
		t.Fatalf("second tenant stored=%v err=%v", stored, err)
	}
	value, ok, err := control.LoadIdempotentResponse("tenant-b", "POST", "/ash_advisories", "request-7")
	if err != nil || !ok || string(value) != `{"id":"b"}` {
		t.Fatalf("tenant-b response=%s ok=%v err=%v", value, ok, err)
	}
}

func TestIdempotencySeparatesRoutes(t *testing.T) {
	control, _ := newVolcanicControl()
	for _, path := range []string{"/ash_advisories", "/sensor_certificates"} {
		stored, err := control.SaveIdempotentResponse("tenant-a", "POST", path, "request-8", []byte(path))
		if err != nil || !stored {
			t.Fatalf("path=%s stored=%v err=%v", path, stored, err)
		}
	}
	value, ok, err := control.LoadIdempotentResponse("tenant-a", "POST", "/sensor_certificates", "request-8")
	if err != nil || !ok || string(value) != "/sensor_certificates" {
		t.Fatalf("route response=%s ok=%v err=%v", value, ok, err)
	}
}

func TestCallbackIdentityIncludesSensorCertificate(t *testing.T) {
	control, _ := newVolcanicControl()
	base := airspace.Callback{TenantID: "tenant-a", StationID: "station-1", SensorCertificateID: "sensor_certificate-1", EventID: "callback-9", Status: "installed"}
	first, err := control.RegisterCallback(base)
	if err != nil || !first {
		t.Fatalf("first callback new=%v err=%v", first, err)
	}
	base.SensorCertificateID = "sensor_certificate-2"
	second, err := control.RegisterCallback(base)
	if err != nil || !second {
		t.Fatalf("second sensor_certificate callback new=%v err=%v", second, err)
	}
}

func TestEnrollmentRejectsCrossTenantSensorCertificate(t *testing.T) {
	control, store := newVolcanicControl()
	sensor_certificate := signedSensorCertificate()
	station := airspace.Station{ID: "station-1", TenantID: "tenant-b", Class: "edge-v2"}
	if err := control.EnrollStation(sensor_certificate, station); !errors.Is(err, airspace.ErrConflict) {
		t.Fatalf("enrollment err=%v", err)
	}
	if _, ok := store.Station(station.ID); ok {
		t.Fatal("cross-tenant station was persisted")
	}
}

func TestEnrollmentRejectsUnsupportedClass(t *testing.T) {
	control, store := newVolcanicControl()
	sensor_certificate := signedSensorCertificate()
	station := airspace.Station{ID: "station-2", TenantID: sensor_certificate.TenantID, Class: "legacy-v1"}
	if err := control.EnrollStation(sensor_certificate, station); !errors.Is(err, airspace.ErrConflict) {
		t.Fatalf("enrollment err=%v", err)
	}
	if _, ok := store.SensorCertificate(sensor_certificate.ID); ok {
		t.Fatal("sensor_certificate was persisted before compatibility passed")
	}
}

func TestEnrollmentRequiresVerifiedSignature(t *testing.T) {
	control, store := newVolcanicControl()
	sensor_certificate := signedSensorCertificate()
	sensor_certificate.Signed = false
	station := airspace.Station{ID: "station-3", TenantID: sensor_certificate.TenantID, Class: "edge-v2"}
	if err := control.EnrollStation(sensor_certificate, station); !errors.Is(err, airspace.ErrConflict) {
		t.Fatalf("enrollment err=%v", err)
	}
	if _, ok := store.Station(station.ID); ok {
		t.Fatal("station was enrolled with an unverified sensor_certificate")
	}
}

func TestApprovalPinsSensorCertificateDigest(t *testing.T) {
	control, _ := newVolcanicControl()
	sensor_certificate := signedSensorCertificate()
	ash_advisory := airspace.AshAdvisory{ID: "ash_advisory-1", TenantID: sensor_certificate.TenantID, SensorCertificateID: sensor_certificate.ID, State: "running", Version: 1}
	if err := control.ApproveAshAdvisory(ash_advisory, sensor_certificate); err != nil {
		t.Fatal(err)
	}
	snapshot, ok := control.SnapshotAshAdvisory(ash_advisory.ID)
	if !ok || snapshot.ApprovedDigest != sensor_certificate.Digest {
		t.Fatalf("approved digest=%q ok=%v", snapshot.ApprovedDigest, ok)
	}
}

func TestPausedAshAdvisoryCannotDispatch(t *testing.T) {
	control, store := newVolcanicControl()
	ash_advisory := airspace.AshAdvisory{ID: "ash_advisory-2", TenantID: "tenant-a", SensorCertificateID: "sensor_certificate-1", ApprovedDigest: "sha256:ok", State: "paused", Version: 4}
	if err := store.PutAshAdvisory(ash_advisory); err != nil {
		t.Fatal(err)
	}
	if err := control.Dispatch(ash_advisory.ID, ash_advisory.Version); !errors.Is(err, airspace.ErrConflict) {
		t.Fatalf("dispatch err=%v", err)
	}
	snapshot, _ := store.AshAdvisory(ash_advisory.ID)
	if snapshot.State != "paused" || snapshot.Version != ash_advisory.Version {
		t.Fatalf("ash_advisory changed=%+v", snapshot)
	}
}

func TestPromotionRequiresHealthyValidationFlights(t *testing.T) {
	control, store := newVolcanicControl()
	ash_advisory := airspace.AshAdvisory{ID: "ash_advisory-3", TenantID: "tenant-a", State: "running", RequiredHealthy: 3, Healthy: 2, Version: 1}
	if err := store.PutAshAdvisory(ash_advisory); err != nil {
		t.Fatal(err)
	}
	if err := control.Promote(ash_advisory.ID, ash_advisory.Version); !errors.Is(err, airspace.ErrConflict) {
		t.Fatalf("promotion err=%v", err)
	}
	snapshot, _ := store.AshAdvisory(ash_advisory.ID)
	if snapshot.State != "running" {
		t.Fatalf("ash_advisory state=%s", snapshot.State)
	}
}

func TestPromotionRejectsFailedValidationFlight(t *testing.T) {
	control, store := newVolcanicControl()
	ash_advisory := airspace.AshAdvisory{ID: "ash_advisory-4", TenantID: "tenant-a", State: "running", RequiredHealthy: 2, Healthy: 2, Failed: 1, Version: 6}
	if err := store.PutAshAdvisory(ash_advisory); err != nil {
		t.Fatal(err)
	}
	if err := control.Promote(ash_advisory.ID, ash_advisory.Version); !errors.Is(err, airspace.ErrConflict) {
		t.Fatalf("promotion err=%v", err)
	}
}

func TestRollbackUsesPreviousVersion(t *testing.T) {
	control, store := newVolcanicControl()
	station := airspace.Station{ID: "station-4", TenantID: "tenant-a", CurrentVersion: "2.4.0", PreviousVersion: "2.3.7", Generation: 9}
	if err := store.PutStation(station); err != nil {
		t.Fatal(err)
	}
	target, err := control.RollbackTarget(station.ID, station.Generation)
	if err != nil || target != station.PreviousVersion {
		t.Fatalf("rollback target=%q err=%v", target, err)
	}
}

func TestRollbackRejectsStaleGeneration(t *testing.T) {
	control, store := newVolcanicControl()
	station := airspace.Station{ID: "station-5", TenantID: "tenant-a", CurrentVersion: "2.4.0", PreviousVersion: "2.3.7", Generation: 12}
	if err := store.PutStation(station); err != nil {
		t.Fatal(err)
	}
	if _, err := control.RollbackTarget(station.ID, 11); !errors.Is(err, airspace.ErrConflict) {
		t.Fatalf("rollback err=%v", err)
	}
}

func TestSafetyAlertStaysOpenWhileAlertsRemain(t *testing.T) {
	control, store := newVolcanicControl()
	ash_advisory := airspace.AshAdvisory{ID: "ash_advisory-5", TenantID: "tenant-a", State: "paused"}
	if err := store.PutAshAdvisory(ash_advisory); err != nil {
		t.Fatal(err)
	}
	if err := control.CloseSafetyAlert(ash_advisory.ID, 2); !errors.Is(err, airspace.ErrConflict) {
		t.Fatalf("close err=%v", err)
	}
}

func TestSafetyAlertStaysOpenDuringRollback(t *testing.T) {
	control, store := newVolcanicControl()
	ash_advisory := airspace.AshAdvisory{ID: "ash_advisory-6", TenantID: "tenant-a", State: "rolling_back"}
	if err := store.PutAshAdvisory(ash_advisory); err != nil {
		t.Fatal(err)
	}
	if err := control.CloseSafetyAlert(ash_advisory.ID, 0); !errors.Is(err, airspace.ErrConflict) {
		t.Fatalf("close err=%v", err)
	}
}

func TestSensorCertificateSnapshotDoesNotShareLabels(t *testing.T) {
	control, store := newVolcanicControl()
	sensor_certificate := signedSensorCertificate()
	if err := store.PutSensorCertificate(sensor_certificate); err != nil {
		t.Fatal(err)
	}
	snapshot, _ := control.SnapshotSensorCertificate(sensor_certificate.ID)
	snapshot.Labels["ring"] = "fleet"
	again, _ := control.SnapshotSensorCertificate(sensor_certificate.ID)
	if again.Labels["ring"] != "validation_flight" || sensor_certificate.Labels["ring"] != "validation_flight" {
		t.Fatalf("labels leaked: stored=%v input=%v", again.Labels, sensor_certificate.Labels)
	}
}

func TestSensorCertificateSnapshotDoesNotShareClasses(t *testing.T) {
	control, store := newVolcanicControl()
	sensor_certificate := signedSensorCertificate()
	if err := store.PutSensorCertificate(sensor_certificate); err != nil {
		t.Fatal(err)
	}
	snapshot, _ := control.SnapshotSensorCertificate(sensor_certificate.ID)
	snapshot.StationClasses[0] = "legacy-v1"
	again, _ := control.SnapshotSensorCertificate(sensor_certificate.ID)
	if again.StationClasses[0] != "edge-v2" || sensor_certificate.StationClasses[0] != "edge-v2" {
		t.Fatalf("classes leaked: stored=%v input=%v", again.StationClasses, sensor_certificate.StationClasses)
	}
}

func TestAshAdvisorySnapshotDoesNotShareStations(t *testing.T) {
	control, store := newVolcanicControl()
	ash_advisory := airspace.AshAdvisory{ID: "ash_advisory-7", TenantID: "tenant-a", StationIDs: []string{"station-1", "station-2"}}
	if err := store.PutAshAdvisory(ash_advisory); err != nil {
		t.Fatal(err)
	}
	snapshot, _ := control.SnapshotAshAdvisory(ash_advisory.ID)
	snapshot.StationIDs[0] = "station-x"
	again, _ := control.SnapshotAshAdvisory(ash_advisory.ID)
	if again.StationIDs[0] != "station-1" || ash_advisory.StationIDs[0] != "station-1" {
		t.Fatalf("stations leaked: stored=%v input=%v", again.StationIDs, ash_advisory.StationIDs)
	}
}

func TestRestoredLabelsAreWritableAndIsolated(t *testing.T) {
	control, _ := newVolcanicControl()
	snapshot := map[string]string{"ring": "validation_flight"}
	restored := control.RestoreSensorCertificateLabels(snapshot)
	restored["region"] = "north"
	restored["ring"] = "fleet"
	if snapshot["ring"] != "validation_flight" || snapshot["region"] != "" {
		t.Fatalf("snapshot was mutated: %v", snapshot)
	}
}

func TestRetryWaitStopsOnCancellation(t *testing.T) {
	control, _ := newVolcanicControl()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	started := time.Now()
	err := control.WaitRetry(ctx, time.Second)
	if !errors.Is(err, context.Canceled) || time.Since(started) > 200*time.Millisecond {
		t.Fatalf("wait err=%v elapsed=%s", err, time.Since(started))
	}
}

func TestDownloadContextKeepsParentCancellation(t *testing.T) {
	control, _ := newVolcanicControl()
	parent, cancel := context.WithCancel(context.Background())
	cancel()
	err := control.RunDownload(parent, time.Minute, func(ctx context.Context) error { return ctx.Err() })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("download err=%v", err)
	}
}

func TestWorkerLeaseRejectsForeignRelease(t *testing.T) {
	control, _ := newVolcanicControl()
	now := time.Now()
	if !control.AcquireWorker("worker-a", now, time.Minute) {
		t.Fatal("worker-a did not acquire lease")
	}
	if control.ReleaseWorker("worker-b") {
		t.Fatal("worker-b released worker-a lease")
	}
	if control.AcquireWorker("worker-b", now.Add(time.Second), time.Minute) {
		t.Fatal("worker-b acquired an active foreign lease")
	}
}

func TestExpiredWorkerLeaseCannotRenew(t *testing.T) {
	control, _ := newVolcanicControl()
	now := time.Now()
	if !control.AcquireWorker("worker-a", now, time.Second) {
		t.Fatal("worker-a did not acquire lease")
	}
	if control.RenewWorker("worker-a", now.Add(time.Second), time.Minute) {
		t.Fatal("expired lease was renewed")
	}
	if !control.AcquireWorker("worker-b", now.Add(time.Second), time.Minute) {
		t.Fatal("worker-b could not take expired lease")
	}
}

func TestConcurrentLaneCapacityDoesNotOversubscribe(t *testing.T) {
	control, _ := newVolcanicControl()
	start := make(chan struct{})
	results := make(chan error, 2)
	var ready sync.WaitGroup
	ready.Add(2)
	for range 2 {
		go func() {
			ready.Done()
			<-start
			results <- control.ReserveLane("tenant-a", "north", 1)
		}()
	}
	ready.Wait()
	close(start)
	var successes int
	for range 2 {
		if err := <-results; err == nil {
			successes++
		}
	}
	if successes != 1 || control.LaneUsage("tenant-a", "north") != 1 {
		t.Fatalf("successes=%d used=%d", successes, control.LaneUsage("tenant-a", "north"))
	}
}

func TestSessionCannotCrossTenant(t *testing.T) {
	control, store := newVolcanicControl()
	now := time.Now()
	if err := store.PutSession(airspace.Session{Token: "token-1", TenantID: "tenant-a", UserID: "operator-1", Role: "release_manager", ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := control.Authenticate("token-1", "tenant-b", "release_manager", now); !errors.Is(err, airspace.ErrUnauthorized) {
		t.Fatalf("authentication err=%v", err)
	}
}

func TestExpiredSessionCannotAuthorize(t *testing.T) {
	control, store := newVolcanicControl()
	now := time.Now()
	if err := store.PutSession(airspace.Session{Token: "token-2", TenantID: "tenant-a", UserID: "operator-2", Role: "release_manager", ExpiresAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := control.Authenticate("token-2", "tenant-a", "release_manager", now); !errors.Is(err, airspace.ErrUnauthorized) {
		t.Fatalf("authentication err=%v", err)
	}
}

func TestLogoutRevokesSession(t *testing.T) {
	control, store := newVolcanicControl()
	now := time.Now()
	if err := store.PutSession(airspace.Session{Token: "token-3", TenantID: "tenant-a", UserID: "operator-3", Role: "release_manager", ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if !control.Logout("token-3", now) {
		t.Fatal("logout did not revoke token")
	}
	if err := control.Authenticate("token-3", "tenant-a", "release_manager", now); !errors.Is(err, airspace.ErrUnauthorized) {
		t.Fatalf("authentication err=%v", err)
	}
}

func TestRoleChangeUpdatesAuthorization(t *testing.T) {
	control, store := newVolcanicControl()
	now := time.Now()
	if err := store.PutSession(airspace.Session{Token: "token-4", TenantID: "tenant-a", UserID: "operator-4", Role: "release_manager", ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := control.ChangeRole("token-4", "auditor"); err != nil {
		t.Fatal(err)
	}
	if err := control.Authenticate("token-4", "tenant-a", "release_manager", now); !errors.Is(err, airspace.ErrUnauthorized) {
		t.Fatalf("old role authentication err=%v", err)
	}
	if err := control.Authenticate("token-4", "tenant-a", "auditor", now); err != nil {
		t.Fatalf("new role authentication err=%v", err)
	}
}

func TestStationQueryDoesNotCrossTenant(t *testing.T) {
	control, store := newVolcanicControl()
	for _, station := range []airspace.Station{{ID: "station-a", TenantID: "tenant-a", Class: "edge-v2"}, {ID: "station-b", TenantID: "tenant-b", Class: "edge-v2"}} {
		if err := store.PutStation(station); err != nil {
			t.Fatal(err)
		}
	}
	page := control.Stations(airspace.Query{TenantID: "tenant-a", Limit: 10})
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].TenantID != "tenant-a" {
		t.Fatalf("page=%+v", page)
	}
}

func TestStationQueryTotalUsesClassFilter(t *testing.T) {
	control, store := newVolcanicControl()
	for _, station := range []airspace.Station{{ID: "station-a", TenantID: "tenant-a", Class: "edge-v2"}, {ID: "station-b", TenantID: "tenant-a", Class: "gateway-v3"}} {
		if err := store.PutStation(station); err != nil {
			t.Fatal(err)
		}
	}
	page := control.Stations(airspace.Query{TenantID: "tenant-a", Class: "edge-v2", Limit: 10})
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].Class != "edge-v2" {
		t.Fatalf("page=%+v", page)
	}
}

func TestSignatureErrorKeepsHTTPClassification(t *testing.T) {
	control, _ := newVolcanicControl()
	err := airspace.WrapOperation("publish", &airspace.SignatureError{Digest: "sha256:bad", Cause: airspace.ErrConflict})
	status, code := control.ErrorResponse(err)
	if status != 422 || code != "signature_invalid" {
		t.Fatalf("status=%d code=%s err=%v", status, code, err)
	}
}
