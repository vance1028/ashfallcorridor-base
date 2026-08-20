package httpapi

import (
	"net/http"
	"strconv"

	"ashfall-corridor-control/internal/domain"
)

type airspace_coordinatorRequest struct {
	Name string                         `json:"name"`
	Role domain.AirspaceCoordinatorRole `json:"role"`
}

func (a *API) createAirspaceCoordinator(w http.ResponseWriter, r *http.Request) {
	var in airspace_coordinatorRequest
	if !decode(w, r, &in) {
		return
	}
	airspace_coordinator, err := a.service.RegisterAirspaceCoordinator(r.Context(), meta(r), in.Name, in.Role)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, airspace_coordinator)
}

func (a *API) ash_advisoryProgress(w http.ResponseWriter, r *http.Request) {
	progress, err := a.service.AshAdvisoryProgress(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, progress)
}

func (a *API) flight_windowVersion(w http.ResponseWriter, r *http.Request) (int64, bool) {
	version, err := strconv.ParseInt(r.URL.Query().Get("version"), 10, 64)
	if err != nil || version < 1 {
		writeError(w, domain.ErrConflict)
		return 0, false
	}
	return version, true
}

func (a *API) startFlightWindow(w http.ResponseWriter, r *http.Request) {
	a.changeFlightWindow(w, r, "start")
}
func (a *API) completeFlightWindow(w http.ResponseWriter, r *http.Request) {
	a.changeFlightWindow(w, r, "complete")
}
func (a *API) cancelFlightWindow(w http.ResponseWriter, r *http.Request) {
	a.changeFlightWindow(w, r, "cancel")
}

func (a *API) changeFlightWindow(w http.ResponseWriter, r *http.Request, action string) {
	version, ok := a.flight_windowVersion(w, r)
	if !ok {
		return
	}
	var err error
	switch action {
	case "start":
		err = a.service.StartFlightWindow(r.Context(), meta(r), r.PathValue("id"), version)
	case "complete":
		err = a.service.CompleteFlightWindow(r.Context(), meta(r), r.PathValue("id"), version)
	case "cancel":
		err = a.service.CancelFlightWindow(r.Context(), meta(r), r.PathValue("id"), version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": action})
}
