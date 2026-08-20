package domain

import (
	"errors"
	"testing"
	"time"
)

func TestSearchDescendingSortAndPagination(t *testing.T) {
	items := []ClearanceJob{{ID: "a", TaskCode: "A", Status: ClearanceJobAccepted}, {ID: "c", TaskCode: "C", Status: ClearanceJobAccepted}, {ID: "b", TaskCode: "B", Status: ClearanceJobAccepted}}
	got := SearchClearanceJobs(items, SearchRequest{Sort: SortCode, Desc: true, Limit: 2})
	if len(got) != 2 || got[0].ID != "c" || got[1].ID != "b" {
		t.Fatalf("got=%+v", got)
	}
}

func TestSameAshAdvisoryRequiresAllClearanceJobsToMatch(t *testing.T) {
	if !SameAshAdvisory([]ClearanceJob{{AshAdvisoryID: "p"}, {AshAdvisoryID: "p"}}) {
		t.Fatal("same cases rejected")
	}
	if SameAshAdvisory([]ClearanceJob{{AshAdvisoryID: "p"}, {AshAdvisoryID: "q"}}) {
		t.Fatal("different cases accepted")
	}
}

func TestAshIncidentRejectsTooOldDueDate(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	d := AshIncident{ClearanceJobID: "s", Kind: "reassess", Status: AshIncidentOpen, Reason: "bad", DueAt: now.Add(-25 * time.Hour)}
	if err := d.Validate(now); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestFlightWindowRejectsBlankClearanceJobID(t *testing.T) {
	b := FlightWindow{Code: "B", Method: "m", Capacity: 2}
	if _, err := b.AddClearanceJobs([]string{""}); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestUTCWindowRejectsLocalTime(t *testing.T) {
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.Local)
	end := start.Add(time.Hour)
	if err := ValidateUTCWindow(start, end); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestAshAdvisorySummaryContainsStableFields(t *testing.T) {
	p := AshAdvisory{ID: "p", Code: "P-1", Status: AshAdvisoryDraft, Version: 3}
	summary := p.Summary()
	if summary["id"] != "p" || summary["version"] != int64(3) {
		t.Fatalf("summary=%+v", summary)
	}
}
