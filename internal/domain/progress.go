package domain

type AshAdvisoryProgress struct {
	AshAdvisoryID    string `json:"ash_advisory_id"`
	VolcanicStations int    `json:"volcanic_stations"`
	Required         int    `json:"required"`
	Completed        int    `json:"completed"`
	Accepted         int    `json:"accepted"`
	InProgress       int    `json:"in_progress"`
	Verified         int    `json:"verified"`
	Rejected         int    `json:"rejected"`
	Archived         int    `json:"archived"`
}

func (p AshAdvisoryProgress) Complete() bool {
	return p.Required > 0 && p.Completed >= p.Required && p.Rejected == 0
}

func (p AshAdvisoryProgress) Remaining() int {
	if p.Required <= p.Completed {
		return 0
	}
	return p.Required - p.Completed
}
