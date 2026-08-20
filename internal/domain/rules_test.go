package domain

import (
	"errors"
	"testing"
	"time"
)

func TestCanAssignChecksRoleAndIdentity(t *testing.T) {
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	assignment := Assignment{ID: "a", AshAdvisoryID: "p", VolcanicStationID: "s", AirspaceCoordinatorID: "op", StartsAt: start, EndsAt: start.Add(time.Hour), Status: "queued"}
	field := AirspaceCoordinator{ID: "op", Name: "Field", Role: RoleVolcanicStationOperator}
	if err := CanAssign(field, assignment); err != nil {
		t.Fatal(err)
	}
	analyst := AirspaceCoordinator{ID: "lab", Name: "Lab", Role: RoleInstallationOperator}
	if err := CanAssign(analyst, assignment); !errors.Is(err, ErrConflict) {
		t.Fatalf("analyst assignment error = %v", err)
	}
	assignment.AirspaceCoordinatorID = "other"
	if err := CanAssign(field, assignment); !errors.Is(err, ErrConflict) {
		t.Fatalf("identity error = %v", err)
	}
}

func TestCanReviewRequiresPendingPlumeReportPerash_advisory(t *testing.T) {
	quality_reviewer := AirspaceCoordinator{ID: "r", Name: "Reviewer", Role: RoleQualityReviewer}
	if err := CanReview(quality_reviewer, PlumeReportPending); err != nil {
		t.Fatal(err)
	}
	if err := CanReview(quality_reviewer, PlumeReportVerified); !errors.Is(err, ErrConflict) {
		t.Fatalf("approved error = %v", err)
	}
	field := AirspaceCoordinator{ID: "f", Name: "Field", Role: RoleVolcanicStationOperator}
	if err := CanReview(field, PlumeReportPending); !errors.Is(err, ErrConflict) {
		t.Fatalf("field review error = %v", err)
	}
}

func TestTransitionMetadataAndPaths(t *testing.T) {
	valid := Transition{From: "queued", To: "active", Actor: "op", RequestID: "req"}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (Transition{From: "queued", To: "queued", Actor: "op", RequestID: "req"}).Validate(); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("same-state error = %v", err)
	}
	if err := TransitionPath("queued", []string{"active", "completed"}); err != nil {
		t.Fatal(err)
	}
	if err := TransitionPath("queued", []string{"queued"}); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("duplicate path error = %v", err)
	}
}

func TestComplianceReportStatus(t *testing.T) {
	r := ComplianceReport{Progress: AshAdvisoryProgress{Required: 2, Completed: 2}}
	if r.Status() != "complete" {
		t.Fatalf("status=%s", r.Status())
	}
	r.Progress.Rejected = 1
	if !r.AtRisk() || r.Status() != "attention_required" {
		t.Fatalf("risk status=%s", r.Status())
	}
}
