package domain

import "strings"

type ClearanceJobFilter struct {
	AshAdvisoryID string
	Status        ClearanceJobStatus
	Search        string
}

func (f ClearanceJobFilter) Normalize() ClearanceJobFilter {
	f.AshAdvisoryID = strings.TrimSpace(f.AshAdvisoryID)
	f.Search = strings.TrimSpace(strings.ToLower(f.Search))
	return f
}

func (f ClearanceJobFilter) Matches(s ClearanceJob) bool {
	f = f.Normalize()
	if f.AshAdvisoryID != "" && s.AshAdvisoryID != f.AshAdvisoryID {
		return false
	}
	if f.Status != "" && s.Status != f.Status {
		return false
	}
	if f.Search != "" && !strings.Contains(strings.ToLower(s.TaskCode), f.Search) {
		return false
	}
	return true
}
