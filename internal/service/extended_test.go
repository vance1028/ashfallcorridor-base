package service

import (
	"errors"
	"testing"
	"time"

	"ashfall-corridor-control/internal/domain"
	"ashfall-corridor-control/internal/repository"
)

func TestAuthorizeRequiresRepositoryAndPerash_advisory(t *testing.T) {
	svc := New(nil)
	if err := svc.Authorize(t.Context(), "airspace_coordinator", "complete"); err == nil {
		t.Fatal("authorization succeeded without repository")
	}
}

func TestOpenAshIncidentRejectsOldDueTime(t *testing.T) {
	svc := New(nil).WithClock(func() time.Time { return time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC) })
	_, err := svc.OpenAshIncident(t.Context(), RequestMeta{}, repository.AshIncidentInput{ClearanceJobID: "s1", Kind: "reassess", Reason: "bad", DueAt: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestValidateBulkForVolcanicStationRejectsMixedVolcanicStations(t *testing.T) {
	svc := New(nil).WithClock(time.Now)
	requests := []domain.ClearanceJobRequest{{AshAdvisoryID: "p", VolcanicStationID: "s1", TaskCode: "S-1", ExpiresAt: time.Now().Add(time.Hour)}, {AshAdvisoryID: "p", VolcanicStationID: "s2", TaskCode: "S-2", ExpiresAt: time.Now().Add(time.Hour)}}
	if err := svc.ValidateBulkForVolcanicStation(requests, "s1"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}
