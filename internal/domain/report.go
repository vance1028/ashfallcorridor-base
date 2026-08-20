package domain

import "time"

type ComplianceReport struct {
	AshAdvisoryID    string
	GeneratedAt      time.Time
	Progress         AshAdvisoryProgress
	Expiring         []ClearanceJob
	OpenAshIncidents int
}

func (r ComplianceReport) AtRisk() bool {
	return len(r.Expiring) > 0 || r.OpenAshIncidents > 0 || r.Progress.Rejected > 0
}

func (r ComplianceReport) Status() string {
	if r.AtRisk() {
		return "attention_required"
	}
	if r.Progress.Complete() {
		return "complete"
	}
	return "in_progress"
}
