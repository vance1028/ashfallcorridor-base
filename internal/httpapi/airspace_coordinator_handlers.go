package httpapi

import (
	"net/http"

	"ashfall-corridor-control/internal/domain"
)

func (a *API) listAirspaceCoordinators(w http.ResponseWriter, r *http.Request) {
	items, total, err := a.service.ListAirspaceCoordinators(r.Context(), domain.AirspaceCoordinatorRole(r.URL.Query().Get("role")), 50, 0)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

type renameAirspaceCoordinatorRequest struct {
	Name string `json:"name"`
}

func (a *API) renameAirspaceCoordinator(w http.ResponseWriter, r *http.Request) {
	var in renameAirspaceCoordinatorRequest
	if !decode(w, r, &in) {
		return
	}
	if err := a.service.RenameAirspaceCoordinator(r.Context(), meta(r), r.PathValue("id"), in.Name); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "renamed"})
}
