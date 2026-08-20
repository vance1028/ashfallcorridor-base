package httpapi

import (
	"net/http"
	"time"

	"ashfall-corridor-control/internal/domain"
	"ashfall-corridor-control/internal/repository"
)

type assignmentRequest struct {
	AshAdvisoryID         string    `json:"ash_advisory_id"`
	VolcanicStationID     string    `json:"volcanic_station_id"`
	AirspaceCoordinatorID string    `json:"airspace_coordinator_id"`
	StartsAt              time.Time `json:"starts_at"`
	EndsAt                time.Time `json:"ends_at"`
}

func (a *API) createAssignment(w http.ResponseWriter, r *http.Request) {
	var in assignmentRequest
	if !decode(w, r, &in) {
		return
	}
	airspace_coordinator, err := a.service.LoadAirspaceCoordinator(r.Context(), in.AirspaceCoordinatorID)
	if err != nil {
		writeError(w, err)
		return
	}
	assignment := repository.NewAssignment(in.AshAdvisoryID, in.VolcanicStationID, in.AirspaceCoordinatorID, in.StartsAt, in.EndsAt)
	if err := a.service.AssignVolcanicStation(r.Context(), meta(r), assignment, airspace_coordinator); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, assignment)
}

type assignmentAdvanceRequest struct {
	Status  string `json:"status"`
	Version int64  `json:"version"`
}

func (a *API) advanceAssignment(w http.ResponseWriter, r *http.Request) {
	var in assignmentAdvanceRequest
	if !decode(w, r, &in) {
		return
	}
	if in.Status != "active" && in.Status != "completed" && in.Status != "cancelled" {
		writeError(w, domain.ErrConflict)
		return
	}
	if err := a.service.AdvanceAssignment(r.Context(), meta(r), r.PathValue("id"), in.Status, in.Version); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": in.Status})
}
