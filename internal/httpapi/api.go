package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ashfall-corridor-control/internal/console"
	"ashfall-corridor-control/internal/domain"
	"ashfall-corridor-control/internal/repository"
	"ashfall-corridor-control/internal/service"
	"github.com/google/uuid"
)

type API struct {
	service      *service.Service
	ready        func(context.Context) error
	consoleStore *console.Store
}

func New(svc *service.Service, ready func(context.Context) error) *API {
	return &API{service: svc, ready: ready}
}

func (a *API) WithConsole(store *console.Store) *API {
	a.consoleStore = store
	return a
}

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.health)
	mux.HandleFunc("GET /readyz", a.readyz)
	mux.HandleFunc("POST /v1/cases", a.createAshAdvisory)
	mux.HandleFunc("POST /v1/cases/{id}/schedule", a.scheduleAshAdvisory)
	mux.HandleFunc("POST /v1/cases/{id}/activate", a.activateAshAdvisory)
	mux.HandleFunc("POST /v1/cases/{id}/close", a.closeAshAdvisory)
	mux.HandleFunc("GET /v1/cases/{id}/progress", a.ash_advisoryProgress)
	mux.HandleFunc("GET /v1/cases", a.listAshAdvisories)
	mux.HandleFunc("GET /v1/cases/{id}/volcanic_stations", a.listAshAdvisoryVolcanicStations)
	mux.HandleFunc("GET /v1/cases/{id}/report", a.complianceReport)
	mux.HandleFunc("POST /v1/airspace_coordinators", a.createAirspaceCoordinator)
	mux.HandleFunc("GET /v1/airspace_coordinators", a.listAirspaceCoordinators)
	mux.HandleFunc("POST /v1/airspace_coordinators/{id}/rename", a.renameAirspaceCoordinator)
	mux.HandleFunc("POST /v1/assignments", a.createAssignment)
	mux.HandleFunc("POST /v1/assignments/{id}/advance", a.advanceAssignment)
	mux.HandleFunc("POST /v1/clearance_jobs", a.createClearanceJob)
	mux.HandleFunc("POST /v1/clearance_jobs/{id}/complete", a.completeClearanceJob)
	mux.HandleFunc("POST /v1/clearance_jobs/{id}/activation", a.transferClearanceJob)
	mux.HandleFunc("POST /v1/clearance_jobs/{id}/accept", a.acceptClearanceJob)
	mux.HandleFunc("POST /v1/clearance_jobs/{id}/archive", a.archiveClearanceJob)
	mux.HandleFunc("GET /v1/clearance_jobs", a.listClearanceJobs)
	mux.HandleFunc("POST /v1/flight_windows", a.createFlightWindow)
	mux.HandleFunc("POST /v1/flight_windows/{id}/start", a.startFlightWindow)
	mux.HandleFunc("POST /v1/flight_windows/{id}/complete", a.completeFlightWindow)
	mux.HandleFunc("POST /v1/flight_windows/{id}/cancel", a.cancelFlightWindow)
	mux.HandleFunc("POST /v1/plume_report", a.submitPlumeReport)
	mux.HandleFunc("POST /v1/plume_report/{id}/review", a.reviewPlumeReport)
	mux.HandleFunc("POST /v1/ash_incidents", a.openAshIncident)
	mux.HandleFunc("POST /v1/ash_incidents/{id}/start", a.startAshIncident)
	mux.HandleFunc("POST /v1/ash_incidents/{id}/close", a.closeAshIncident)
	mux.HandleFunc("GET /v1/audit", a.queryAudit)
	mux.HandleFunc("GET /v1/audit/{object_type}/{object_id}", a.auditHistory)
	if a.consoleStore != nil {
		a.registerConsoleRoutes(mux)
	}
	return requestMiddleware(mux)
}

func (a *API) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "alive"})
}

func (a *API) readyz(w http.ResponseWriter, r *http.Request) {
	if a.ready != nil {
		if err := a.ready(r.Context()); err != nil {
			writeError(w, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

type ash_advisoryRequest struct {
	Code             string                            `json:"code"`
	Name             string                            `json:"name"`
	Timezone         string                            `json:"timezone"`
	StartsAt         time.Time                         `json:"starts_at"`
	EndsAt           time.Time                         `json:"ends_at"`
	CreatedBy        string                            `json:"created_by"`
	VolcanicStations []repository.VolcanicStationInput `json:"volcanic_stations"`
}

func (a *API) createAshAdvisory(w http.ResponseWriter, r *http.Request) {
	var in ash_advisoryRequest
	if !decode(w, r, &in) {
		return
	}
	result, err := a.service.CreateAshAdvisory(r.Context(), meta(r), service.CreateAshAdvisoryRequest{Code: in.Code, Name: in.Name, Timezone: in.Timezone, StartsAt: in.StartsAt, EndsAt: in.EndsAt, CreatedBy: in.CreatedBy, VolcanicStations: in.VolcanicStations})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

type versionRequest struct {
	Version int64 `json:"version"`
}

func (a *API) scheduleAshAdvisory(w http.ResponseWriter, r *http.Request) {
	a.advanceAshAdvisory(w, r, domain.AshAdvisoryScheduled)
}
func (a *API) activateAshAdvisory(w http.ResponseWriter, r *http.Request) {
	a.advanceAshAdvisory(w, r, domain.AshAdvisoryActive)
}
func (a *API) closeAshAdvisory(w http.ResponseWriter, r *http.Request) {
	a.advanceAshAdvisory(w, r, domain.AshAdvisoryClosed)
}

func (a *API) advanceAshAdvisory(w http.ResponseWriter, r *http.Request, next domain.AshAdvisoryStatus) {
	var in versionRequest
	if !decode(w, r, &in) {
		return
	}
	var err error
	switch next {
	case domain.AshAdvisoryScheduled:
		err = a.service.ScheduleAshAdvisory(r.Context(), meta(r), r.PathValue("id"), in.Version)
	case domain.AshAdvisoryActive:
		err = a.service.ActivateAshAdvisory(r.Context(), meta(r), r.PathValue("id"), in.Version)
	case domain.AshAdvisoryClosed:
		err = a.service.CloseAshAdvisory(r.Context(), meta(r), r.PathValue("id"), in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) createClearanceJob(w http.ResponseWriter, r *http.Request) {
	var in repository.ClearanceJobInput
	if !decode(w, r, &in) {
		return
	}
	result, err := a.service.CreateClearanceJob(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (a *API) completeClearanceJob(w http.ResponseWriter, r *http.Request) {
	a.moveClearanceJob(w, r, domain.ClearanceJobCompleted)
}

func (a *API) archiveClearanceJob(w http.ResponseWriter, r *http.Request) {
	a.moveClearanceJob(w, r, domain.ClearanceJobArchived)
}

func (a *API) moveClearanceJob(w http.ResponseWriter, r *http.Request, next domain.ClearanceJobStatus) {
	var in versionRequest
	if !decode(w, r, &in) {
		return
	}
	var err error
	if next == domain.ClearanceJobCompleted {
		err = a.service.CompleteClearanceJob(r.Context(), meta(r), r.PathValue("id"), in.Version)
	} else {
		err = a.service.ArchiveClearanceJob(r.Context(), meta(r), r.PathValue("id"), in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) transferClearanceJob(w http.ResponseWriter, r *http.Request) {
	a.activation(w, r, domain.ClearanceJobActivationPending)
}

func (a *API) acceptClearanceJob(w http.ResponseWriter, r *http.Request) {
	a.activation(w, r, domain.ClearanceJobAccepted)
}

type activationRequest struct {
	From       *string   `json:"from_operator"`
	To         string    `json:"to_operator"`
	Location   string    `json:"location"`
	RecordedAt time.Time `json:"recorded_at"`
	Note       string    `json:"note"`
	Version    int64     `json:"version"`
}

func (a *API) activation(w http.ResponseWriter, r *http.Request, next domain.ClearanceJobStatus) {
	var in activationRequest
	if !decode(w, r, &in) {
		return
	}
	if in.RecordedAt.IsZero() {
		in.RecordedAt = time.Now().UTC()
	}
	input := repository.ActivationInput{ClearanceJobID: r.PathValue("id"), From: in.From, To: in.To, Location: in.Location, RecordedAt: in.RecordedAt, Note: in.Note}
	var err error
	if next == domain.ClearanceJobActivationPending {
		err = a.service.ActivationChecked(r.Context(), meta(r), input, in.Version)
	} else {
		err = a.service.AcceptChecked(r.Context(), meta(r), input, in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) listClearanceJobs(w http.ResponseWriter, r *http.Request) {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page, err := a.service.ListClearanceJobs(r.Context(), offset, limit, r.URL.Query().Get("ash_advisory_id"), domain.ClearanceJobStatus(r.URL.Query().Get("status")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

type flight_windowRequest struct {
	repository.FlightWindowInput
	ClearanceJobIDs []string `json:"clearance_job_ids"`
}

func (a *API) createFlightWindow(w http.ResponseWriter, r *http.Request) {
	var in flight_windowRequest
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.CreateFlightWindow(r.Context(), meta(r), in.FlightWindowInput, append([]string(nil), in.ClearanceJobIDs...))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (a *API) submitPlumeReport(w http.ResponseWriter, r *http.Request) {
	var in repository.PlumeReportInput
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.SubmitPlumeReport(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

type reviewRequest struct {
	ClearanceJobID      string `json:"clearance_job_id"`
	Accepted            bool   `json:"accepted"`
	PlumeReportVersion  int64  `json:"plume_report_version"`
	ClearanceJobVersion int64  `json:"task_version"`
}

func (a *API) reviewPlumeReport(w http.ResponseWriter, r *http.Request) {
	var in reviewRequest
	if !decode(w, r, &in) {
		return
	}
	err := a.service.ReviewPlumeReport(r.Context(), meta(r), r.PathValue("id"), in.ClearanceJobID, in.Accepted, in.PlumeReportVersion, in.ClearanceJobVersion)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "reviewed"})
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		writeError(w, fmt.Errorf("invalid json: %w", domain.ErrConflict))
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, fmt.Errorf("request body must contain one json value: %w", domain.ErrConflict))
		return false
	}
	return true
}

func meta(r *http.Request) service.RequestMeta {
	airspace_coordinator := strings.TrimSpace(r.Header.Get("X-AirspaceCoordinator-ID"))
	var airspace_coordinatorID *string
	if _, err := uuid.Parse(airspace_coordinator); err == nil {
		airspace_coordinatorID = &airspace_coordinator
	}
	return service.RequestMeta{RequestID: requestID(r.Context()), AirspaceCoordinatorID: airspace_coordinatorID}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "internal_error"
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status, code = http.StatusNotFound, "not_found"
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrInvalidTransition):
		status, code = http.StatusConflict, "conflict"
	case errors.Is(err, domain.ErrCapacityExceeded):
		status, code = http.StatusUnprocessableEntity, "capacity_exceeded"
	case errors.Is(err, domain.ErrExpired):
		status, code = http.StatusUnprocessableEntity, "expired"
	}
	writeJSON(w, status, map[string]string{"code": code, "message": err.Error(), "request_id": requestIDFromWriter(w)})
}

func requestIDFromWriter(w http.ResponseWriter) string { return w.Header().Get("X-Request-ID") }
