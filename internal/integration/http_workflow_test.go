package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"ashfall-corridor-control/internal/domain"
	"ashfall-corridor-control/internal/httpapi"
	"ashfall-corridor-control/internal/repository"
	"ashfall-corridor-control/internal/service"
)

func apiRequest(t *testing.T, handler http.Handler, method, path string, body any, airspace_coordinatorID string, wantStatus int, target any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", "http-contract")
	if airspace_coordinatorID != "" {
		req.Header.Set("X-AirspaceCoordinator-ID", airspace_coordinatorID)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != wantStatus {
		t.Fatalf("%s %s status=%d want=%d body=%s", method, path, res.Code, wantStatus, res.Body.String())
	}
	if res.Header().Get("X-Request-ID") != "http-contract" {
		t.Fatalf("%s %s request id=%q", method, path, res.Header().Get("X-Request-ID"))
	}
	if target != nil {
		if err := json.Unmarshal(res.Body.Bytes(), target); err != nil {
			t.Fatalf("%s %s decode response: %v body=%s", method, path, err, res.Body.String())
		}
	}
}

func createAirspaceCoordinatorHTTP(t *testing.T, handler http.Handler, name string, role domain.AirspaceCoordinatorRole) domain.AirspaceCoordinator {
	t.Helper()
	var airspace_coordinator domain.AirspaceCoordinator
	apiRequest(t, handler, http.MethodPost, "/v1/airspace_coordinators", map[string]any{"name": name, "role": role}, "", http.StatusCreated, &airspace_coordinator)
	if airspace_coordinator.ID == "" || airspace_coordinator.Role != role {
		t.Fatalf("airspace_coordinator=%+v", airspace_coordinator)
	}
	return airspace_coordinator
}

func TestHTTPWorkflowCoversPublicBackendRoutes(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	now := time.Now().UTC().Truncate(time.Second)
	svc := service.New(repository.NewPostgres(pool)).WithClock(func() time.Time { return now })
	handler := httpapi.New(svc, pool.Ping).Handler()

	apiRequest(t, handler, http.MethodGet, "/healthz", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/readyz", nil, "", http.StatusOK, nil)

	field := createAirspaceCoordinatorHTTP(t, handler, "VolcanicStationOperator Lin", domain.RoleVolcanicStationOperator)
	installationOperator := createAirspaceCoordinatorHTTP(t, handler, "InstallationOperator Zhao", domain.RoleInstallationOperator)
	reviewer := createAirspaceCoordinatorHTTP(t, handler, "Safety Reviewer Chen", domain.RoleQualityReviewer)
	apiRequest(t, handler, http.MethodPost, "/v1/airspace_coordinators/"+field.ID+"/rename", map[string]any{"name": "Senior VolcanicStationOperator Lin"}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/airspace_coordinators?role=volcanic_station_operator", nil, "", http.StatusOK, nil)

	request := map[string]any{
		"code": "HTTP-PLAN", "name": "HTTP workflow", "timezone": "UTC",
		"starts_at": now.Add(-time.Minute), "ends_at": now.Add(24 * time.Hour), "created_by": field.ID,
		"volcanic_stations": []map[string]any{{"code": "MANAGED_DEVICE-01", "airspace_lane": "A-101", "required_successes": 2}},
	}
	var ash_advisory service.CreateAshAdvisoryResponse
	apiRequest(t, handler, http.MethodPost, "/v1/cases", request, field.ID, http.StatusCreated, &ash_advisory)
	if ash_advisory.AshAdvisory.ID == "" || len(ash_advisory.VolcanicStationIDs) != 1 {
		t.Fatalf("ash_advisory=%+v", ash_advisory)
	}
	ash_advisoryID, volcanic_stationID := ash_advisory.AshAdvisory.ID, ash_advisory.VolcanicStationIDs[0]
	apiRequest(t, handler, http.MethodGet, "/v1/cases?search=HTTP", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/cases/"+ash_advisoryID+"/volcanic_stations", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/cases/"+ash_advisoryID+"/schedule", map[string]any{"version": 1}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/cases/"+ash_advisoryID+"/activate", map[string]any{"version": 2}, field.ID, http.StatusOK, nil)

	var assignment domain.Assignment
	apiRequest(t, handler, http.MethodPost, "/v1/assignments", map[string]any{
		"ash_advisory_id": ash_advisoryID, "volcanic_station_id": volcanic_stationID, "airspace_coordinator_id": field.ID,
		"starts_at": now.Add(-time.Minute), "ends_at": now.Add(time.Hour),
	}, field.ID, http.StatusCreated, &assignment)
	apiRequest(t, handler, http.MethodPost, "/v1/assignments/"+assignment.ID+"/advance", map[string]any{"status": "active", "version": 1}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/assignments/"+assignment.ID+"/advance", map[string]any{"status": "completed", "version": 2}, field.ID, http.StatusOK, nil)

	createClearanceJob := func(code string) domain.ClearanceJob {
		var task domain.ClearanceJob
		apiRequest(t, handler, http.MethodPost, "/v1/clearance_jobs", map[string]any{
			"ash_advisory_id": ash_advisoryID, "volcanic_station_id": volcanic_stationID, "task_code": code, "expires_at": now.Add(12 * time.Hour),
		}, field.ID, http.StatusCreated, &task)
		apiRequest(t, handler, http.MethodPost, "/v1/clearance_jobs/"+task.ID+"/complete", map[string]any{"version": 1}, field.ID, http.StatusOK, nil)
		apiRequest(t, handler, http.MethodPost, "/v1/clearance_jobs/"+task.ID+"/activation", map[string]any{
			"to_operator": field.ID, "location": "A-101", "recorded_at": now, "version": 2,
		}, field.ID, http.StatusOK, nil)
		apiRequest(t, handler, http.MethodPost, "/v1/clearance_jobs/"+task.ID+"/accept", map[string]any{
			"from_operator": field.ID, "to_operator": installationOperator.ID, "location": "East volcanic_station station", "recorded_at": now.Add(time.Minute), "version": 3,
		}, installationOperator.ID, http.StatusOK, nil)
		return task
	}

	first := createClearanceJob("HTTP-TASK-01")
	apiRequest(t, handler, http.MethodGet, "/v1/clearance_jobs?ash_advisory_id="+ash_advisoryID+"&status=accepted", nil, "", http.StatusOK, nil)
	var flight_window map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/flight_windows", map[string]any{
		"code": "HTTP-ROUND-01", "method": "evening-volcanic_station", "capacity": 1, "clearance_job_ids": []string{first.ID},
	}, installationOperator.ID, http.StatusCreated, &flight_window)
	flight_windowID := flight_window["id"]
	apiRequest(t, handler, http.MethodPost, "/v1/flight_windows/"+flight_windowID+"/start?version=1", nil, installationOperator.ID, http.StatusOK, nil)
	var plume_report map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/plume_report", map[string]any{
		"clearance_job_id": first.ID, "flight_window_id": flight_windowID, "recorded_by": installationOperator.ID,
		"risk_score": 3.5, "scale": "volcanic_station-risk", "alert_threshold": 5.0, "observed_at": now,
	}, installationOperator.ID, http.StatusCreated, &plume_report)
	apiRequest(t, handler, http.MethodPost, "/v1/plume_report/"+plume_report["id"]+"/review", map[string]any{
		"clearance_job_id": first.ID, "accepted": true, "plume_report_version": 1, "task_version": 5,
	}, reviewer.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/flight_windows/"+flight_windowID+"/complete?version=2", nil, installationOperator.ID, http.StatusOK, nil)

	var safety_alert map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/ash_incidents", map[string]any{
		"clearance_job_id": first.ID, "kind": "close_record", "reason": "scheduled record closure", "due_at": now.Add(time.Hour),
	}, field.ID, http.StatusCreated, &safety_alert)
	apiRequest(t, handler, http.MethodPost, "/v1/ash_incidents/"+safety_alert["id"]+"/start", nil, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/ash_incidents/"+safety_alert["id"]+"/close", nil, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/clearance_jobs/"+first.ID+"/archive", map[string]any{"version": 6}, field.ID, http.StatusOK, nil)

	second := createClearanceJob("HTTP-TASK-02")
	var cancelFlightWindow map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/flight_windows", map[string]any{
		"code": "HTTP-ROUND-02", "method": "evening-volcanic_station", "capacity": 1, "clearance_job_ids": []string{second.ID},
	}, installationOperator.ID, http.StatusCreated, &cancelFlightWindow)
	apiRequest(t, handler, http.MethodPost, "/v1/flight_windows/"+cancelFlightWindow["id"]+"/cancel?version=1", nil, installationOperator.ID, http.StatusOK, nil)
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM clearance_jobs WHERE id=$1`, second.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.ClearanceJobAccepted) {
		t.Fatalf("cancelled flight_window left task status=%s", status)
	}
	var collected int
	if err := pool.QueryRow(ctx, `SELECT completed_installs FROM volcanic_stations WHERE id=$1`, volcanic_stationID).Scan(&collected); err != nil {
		t.Fatal(err)
	}
	if collected != 2 {
		t.Fatalf("volcanic_station completed_installs=%d want=2", collected)
	}

	apiRequest(t, handler, http.MethodGet, "/v1/cases/"+ash_advisoryID+"/progress", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/cases/"+ash_advisoryID+"/report", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, fmt.Sprintf("/v1/audit/volcanic_station_task/%s?limit=20", first.ID), nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/cases/"+ash_advisoryID+"/close", map[string]any{"version": 3}, field.ID, http.StatusOK, nil)
}
