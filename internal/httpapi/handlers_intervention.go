package httpapi

import (
	"net/http"

	"ashfall-corridor-control/internal/repository"
)

func (a *API) openAshIncident(w http.ResponseWriter, r *http.Request) {
	var in repository.AshIncidentInput
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.OpenAshIncident(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (a *API) closeAshIncident(w http.ResponseWriter, r *http.Request) {
	if err := a.service.CloseAshIncident(r.Context(), meta(r), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "closed"})
}

func (a *API) startAshIncident(w http.ResponseWriter, r *http.Request) {
	if err := a.service.MarkAshIncidentInProgress(r.Context(), meta(r), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "in_progress"})
}
