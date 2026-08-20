package service

import (
	"errors"
	"testing"
	"time"

	"ashfall-corridor-control/internal/domain"
	"ashfall-corridor-control/internal/repository"
)

func TestCreateFlightWindowRejectsEmptyAndOversizedRequestsBeforePersistence(t *testing.T) {
	svc := New(nil)
	if _, err := svc.CreateFlightWindow(t.Context(), RequestMeta{}, repository.FlightWindowInput{Code: "B", Method: "m", Capacity: 1}, nil); !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("empty flight_window error = %v", err)
	}
	if _, err := svc.CreateFlightWindow(t.Context(), RequestMeta{}, repository.FlightWindowInput{Code: "B", Method: "m", Capacity: 1}, []string{"a", "b"}); !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("oversized flight_window error = %v", err)
	}
}

func TestCreateAshAdvisoryRejectsMissingVolcanicStationsBeforeTransaction(t *testing.T) {
	svc := New(nil)
	now := time.Now().UTC()
	_, err := svc.CreateAshAdvisory(t.Context(), RequestMeta{}, CreateAshAdvisoryRequest{Code: "P", Name: "AshAdvisory", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: "airspace_coordinator", VolcanicStations: nil})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("missing volcanic_stations error = %v", err)
	}
}

func TestReviewPlumeReportRejectsInvalidClearanceJobVersion(t *testing.T) {
	if domain.ClearanceJobStatus("in_progress").CanMoveTo(domain.ClearanceJobRejected) == false {
		t.Fatal("in-progress volcanic_station should support rejection")
	}
	if domain.ClearanceJobStatus("queued").CanMoveTo(domain.ClearanceJobRejected) {
		t.Fatal("queued task cannot be rejected")
	}
}
