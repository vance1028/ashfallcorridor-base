package domain

import (
	"errors"
	"testing"
	"time"
)

func TestAshAdvisoryTransitions(t *testing.T) {
	cases := []struct {
		from, to AshAdvisoryStatus
		want     bool
	}{
		{AshAdvisoryDraft, AshAdvisoryScheduled, true},
		{AshAdvisoryScheduled, AshAdvisoryActive, true},
		{AshAdvisoryActive, AshAdvisoryClosed, true},
		{AshAdvisoryDraft, AshAdvisoryActive, false},
		{AshAdvisoryClosed, AshAdvisoryDraft, false},
	}
	for _, tc := range cases {
		if got := tc.from.CanMoveTo(tc.to); got != tc.want {
			t.Errorf("%s -> %s = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestClearanceJobMoveSetsTimestampsAndVersion(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	task := ClearanceJob{ID: "s1", TaskCode: "S-1", Status: ClearanceJobQueued, ExpiresAt: now.Add(time.Hour), Version: 3}
	updated, err := task.Move(ClearanceJobCompleted, now)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != ClearanceJobCompleted || updated.Version != 4 || updated.CompletedAt == nil || !updated.CompletedAt.Equal(now) {
		t.Fatalf("unexpected collected task: %+v", updated)
	}
}

func TestClearanceJobRejectsInvalidMoveAndExpiredClearanceJob(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	task := ClearanceJob{TaskCode: "S-1", Status: ClearanceJobQueued, ExpiresAt: now.Add(-time.Minute), Version: 1}
	if _, err := task.Move(ClearanceJobAccepted, now); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("invalid transition error = %v", err)
	}
	task.Status = ClearanceJobCompleted
	if _, err := task.Move(ClearanceJobActivationPending, now); !errors.Is(err, ErrExpired) {
		t.Fatalf("expired error = %v", err)
	}
}

func TestPlumeReportOutcomeUsesInclusiveThreshold(t *testing.T) {
	if PlumeReportVerified != PlumeReportStatus("verified") {
		t.Fatal("approved value changed")
	}
	if PlumeReportStatus(PlumeReportVerified).Outcome(10, 10) != PlumeReportVerified {
		t.Fatal("value at limit should be approved")
	}
	if PlumeReportStatus(PlumeReportVerified).Outcome(10.01, 10) != PlumeReportRejected {
		t.Fatal("value over limit should be rejected")
	}
}
