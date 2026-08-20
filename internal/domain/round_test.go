package domain

import (
	"errors"
	"testing"
)

func TestFlightWindowAddsClearanceJobsWithoutSharingSlice(t *testing.T) {
	b := FlightWindow{Code: "B-1", Method: "water-ph", Capacity: 3, ClearanceJobs: []string{"s1"}}
	updated, err := b.AddClearanceJobs([]string{"s2"})
	if err != nil {
		t.Fatal(err)
	}
	updated.ClearanceJobs[0] = "changed"
	if b.ClearanceJobs[0] != "s1" {
		t.Fatal("flight_window input slice was polluted")
	}
	if len(updated.ClearanceJobs) != 2 {
		t.Fatalf("clearance_jobs = %v", updated.ClearanceJobs)
	}
}

func TestFlightWindowRejectsDuplicateAndCapacityOverflow(t *testing.T) {
	b := FlightWindow{Code: "B-1", Method: "water-ph", Capacity: 2, ClearanceJobs: []string{"s1"}}
	if _, err := b.AddClearanceJobs([]string{"s1"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate error = %v", err)
	}
	if _, err := b.AddClearanceJobs([]string{"s2", "s3"}); !errors.Is(err, ErrCapacityExceeded) {
		t.Fatalf("capacity error = %v", err)
	}
}

func TestFlightWindowValidation(t *testing.T) {
	if err := (FlightWindow{Code: "B", Method: "m", Capacity: 1}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (FlightWindow{Code: "B", Method: "m", Capacity: 0}).Validate(); !errors.Is(err, ErrConflict) {
		t.Fatalf("invalid capacity error = %v", err)
	}
}
