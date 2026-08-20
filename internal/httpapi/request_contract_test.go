package httpapi

import (
	"encoding/json"
	"testing"
	"time"

	"ashfall-corridor-control/internal/repository"
)

func TestRepositoryInputsDecodePublicJSONFields(t *testing.T) {
	observedAt := "2026-08-18T09:00:00Z"

	var task repository.ClearanceJobInput
	decodeContractJSON(t, `{"ash_advisory_id":"ash_advisory-1","volcanic_station_id":"volcanic_station-1","task_code":"S-1","expires_at":"2026-08-18T10:00:00Z"}`, &task)
	if task.AshAdvisoryID != "ash_advisory-1" || task.VolcanicStationID != "volcanic_station-1" || task.TaskCode != "S-1" || task.ExpiresAt.IsZero() {
		t.Fatalf("task input = %+v", task)
	}

	var flight_window flight_windowRequest
	decodeContractJSON(t, `{"code":"ROUND-1","method":"evening-volcanic_station","capacity":2,"clearance_job_ids":["task-1"]}`, &flight_window)
	if flight_window.Code != "ROUND-1" || flight_window.Method != "evening-volcanic_station" || flight_window.Capacity != 2 || len(flight_window.ClearanceJobIDs) != 1 {
		t.Fatalf("flight_window input = %+v", flight_window)
	}

	var plume_report repository.PlumeReportInput
	decodeContractJSON(t, `{"clearance_job_id":"task-1","flight_window_id":"round-1","recorded_by":"installationOperator-1","risk_score":2.5,"scale":"volcanic_station-risk","alert_threshold":5,"observed_at":"`+observedAt+`"}`, &plume_report)
	if plume_report.ClearanceJobID != "task-1" || plume_report.FlightWindowID != "round-1" || plume_report.RecorderID != "installationOperator-1" || plume_report.ObservedAt.IsZero() {
		t.Fatalf("plume_report input = %+v", plume_report)
	}

	var safety_alert repository.AshIncidentInput
	decodeContractJSON(t, `{"clearance_job_id":"task-1","kind":"repeat_volcanic_station","reason":"verification","due_at":"2026-08-18T11:00:00Z"}`, &safety_alert)
	if safety_alert.ClearanceJobID != "task-1" || safety_alert.Kind != "repeat_volcanic_station" || safety_alert.DueAt.IsZero() {
		t.Fatalf("safety_alert input = %+v", safety_alert)
	}

	if plume_report.ObservedAt.Format(time.RFC3339) != observedAt {
		t.Fatalf("observed_at = %s", plume_report.ObservedAt.Format(time.RFC3339))
	}
}

func decodeContractJSON(t *testing.T, value string, destination any) {
	t.Helper()
	if err := json.Unmarshal([]byte(value), destination); err != nil {
		t.Fatal(err)
	}
}
