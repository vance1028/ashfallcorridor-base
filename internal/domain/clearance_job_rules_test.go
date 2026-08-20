package domain

import (
	"errors"
	"testing"
	"time"
)

func TestActivationValidation(t *testing.T) {
	c := Activation{ClearanceJobID: "s1", To: "airspace_coordinator-2", Location: "lab", RecordedAt: time.Now().UTC()}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (Activation{ClearanceJobID: "s1"}).Validate(); !errors.Is(err, ErrConflict) {
		t.Fatalf("missing activation fields = %v", err)
	}
}

func TestClearanceJobInProgressRequiresAcceptedAndUnexpired(t *testing.T) {
	now := time.Now().UTC()
	s := ClearanceJob{Status: ClearanceJobAccepted, ExpiresAt: now.Add(time.Hour)}
	if err := s.CanBePerformed(now); err != nil {
		t.Fatal(err)
	}
	s.Status = ClearanceJobCompleted
	if err := s.CanBePerformed(now); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("status error = %v", err)
	}
	s.Status = ClearanceJobAccepted
	if err := s.CanBePerformed(now.Add(2 * time.Hour)); !errors.Is(err, ErrExpired) {
		t.Fatalf("expiry error = %v", err)
	}
}

func TestPlumeReportDecisionRejectsNegativeLimit(t *testing.T) {
	status, err := PlumeReportDecision(1, 2)
	if err != nil || status != PlumeReportVerified {
		t.Fatalf("decision = %s, %v", status, err)
	}
	if _, err := PlumeReportDecision(1, -1); !errors.Is(err, ErrConflict) {
		t.Fatalf("negative limit error = %v", err)
	}
}
