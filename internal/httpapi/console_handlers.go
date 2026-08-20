package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ashfall-corridor-control/internal/console"
)

func (a *API) registerConsoleRoutes(mux *http.ServeMux) {
	allRoles := []console.Role{console.RoleIncidentCommander, console.RoleAirspaceCoordinator, console.RoleReviewer}
	incidentCommander := []console.Role{console.RoleIncidentCommander}
	leadAndReviewer := []console.Role{console.RoleIncidentCommander, console.RoleReviewer}
	leadAndAirspaceCoordinator := []console.Role{console.RoleIncidentCommander, console.RoleAirspaceCoordinator}
	mux.HandleFunc("POST /api/auth/login", a.consoleLogin)
	mux.HandleFunc("GET /api/auth/info", a.requireConsoleRole(a.consoleUserInfo, allRoles...))
	mux.HandleFunc("POST /api/auth/logout", a.requireConsoleRole(a.consoleLogout, allRoles...))
	mux.HandleFunc("GET /api/dashboard/stats", a.requireConsoleRole(a.consoleDashboard, allRoles...))
	mux.HandleFunc("GET /api/volcanic_station/page", a.requireConsoleRole(a.consoleVolcanicStationPage, allRoles...))
	mux.HandleFunc("GET /api/volcanic_station/list", a.requireConsoleRole(a.consoleVolcanicStationList, allRoles...))
	mux.HandleFunc("GET /api/volcanic_station/{id}", a.requireConsoleRole(a.consoleVolcanicStationByID, allRoles...))
	mux.HandleFunc("POST /api/volcanic_station", a.requireConsoleRole(a.consoleCreateVolcanicStation, incidentCommander...))
	mux.HandleFunc("PUT /api/volcanic_station", a.requireConsoleRole(a.consoleUpdateVolcanicStation, incidentCommander...))
	mux.HandleFunc("DELETE /api/volcanic_station/{id}", a.requireConsoleRole(a.consoleDeleteVolcanicStation, incidentCommander...))
	mux.HandleFunc("GET /api/airspace_coordinator/page", a.requireConsoleRole(a.consoleAirspaceCoordinatorPage, allRoles...))
	mux.HandleFunc("GET /api/airspace_coordinator/list", a.requireConsoleRole(a.consoleAirspaceCoordinatorList, allRoles...))
	mux.HandleFunc("POST /api/airspace_coordinator", a.requireConsoleRole(a.consoleCreateAirspaceCoordinator, incidentCommander...))
	mux.HandleFunc("PUT /api/airspace_coordinator", a.requireConsoleRole(a.consoleUpdateAirspaceCoordinator, incidentCommander...))
	mux.HandleFunc("DELETE /api/airspace_coordinator/{id}", a.requireConsoleRole(a.consoleDeleteAirspaceCoordinator, incidentCommander...))
	mux.HandleFunc("GET /api/mitigation_procedure/page", a.requireConsoleRole(a.consoleMitigationProcedurePage, allRoles...))
	mux.HandleFunc("GET /api/mitigation_procedure/list", a.requireConsoleRole(a.consoleMitigationProcedureList, allRoles...))
	mux.HandleFunc("POST /api/mitigation_procedure", a.requireConsoleRole(a.consoleCreateMitigationProcedure, leadAndReviewer...))
	mux.HandleFunc("PUT /api/mitigation_procedure", a.requireConsoleRole(a.consoleUpdateMitigationProcedure, leadAndReviewer...))
	mux.HandleFunc("DELETE /api/mitigation_procedure/{id}", a.requireConsoleRole(a.consoleDeleteMitigationProcedure, incidentCommander...))
	mux.HandleFunc("GET /api/clearance_order/page", a.requireConsoleRole(a.consoleClearanceOrderPage, allRoles...))
	mux.HandleFunc("POST /api/clearance_order", a.requireConsoleRole(a.consoleCreateClearanceOrder, leadAndAirspaceCoordinator...))
	mux.HandleFunc("PUT /api/clearance_order/status", a.requireConsoleRole(a.consoleUpdateClearanceOrderStatus, allRoles...))
	mux.HandleFunc("GET /api/plume_report/page", a.requireConsoleRole(a.consolePlumeReportPage, allRoles...))
	mux.HandleFunc("GET /api/plume_report/volcanic_station/{volcanic_stationId}", a.requireConsoleRole(a.consolePlumeReportByVolcanicStation, allRoles...))
	mux.HandleFunc("POST /api/plume_report", a.requireConsoleRole(a.consoleCreatePlumeReport, leadAndAirspaceCoordinator...))
	mux.HandleFunc("GET /api/log/page", a.requireConsoleRole(a.consoleLogPage, leadAndReviewer...))
}

type consoleAuthContextKey struct{}

type consoleAuth struct {
	User  console.User
	Token string
}

func bearerToken(r *http.Request) string {
	const prefix = "Bearer "
	value := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(value, prefix) {
		return strings.TrimSpace(strings.TrimPrefix(value, prefix))
	}
	return strings.TrimSpace(r.Header.Get("X-Session-Token"))
}

func (a *API) requireConsoleRole(next http.HandlerFunc, allowed ...console.Role) http.HandlerFunc {
	roles := make(map[console.Role]struct{}, len(allowed))
	for _, role := range allowed {
		roles[role] = struct{}{}
	}
	return func(w http.ResponseWriter, r *http.Request) {
		token := bearerToken(r)
		if token == "" {
			consoleError(w, http.StatusUnauthorized, fmt.Errorf("缺少登录会话"))
			return
		}
		user, err := a.consoleStore.UserBySession(r.Context(), token)
		if err != nil {
			consoleError(w, http.StatusUnauthorized, err)
			return
		}
		if _, ok := roles[user.Role]; !ok {
			consoleError(w, http.StatusForbidden, fmt.Errorf("当前角色无权执行该操作"))
			return
		}
		ctx := context.WithValue(r.Context(), consoleAuthContextKey{}, consoleAuth{User: user, Token: token})
		next(w, r.WithContext(ctx))
	}
}

func consoleIdentity(r *http.Request) consoleAuth {
	identity, _ := r.Context().Value(consoleAuthContextKey{}).(consoleAuth)
	return identity
}

type consoleEnvelope struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func consoleSuccess(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(consoleEnvelope{Code: 200, Message: "success", Data: data})
}

func consoleError(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(consoleEnvelope{Code: status, Message: err.Error()})
}

func decodeConsole(w http.ResponseWriter, r *http.Request, target any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		consoleError(w, http.StatusBadRequest, fmt.Errorf("请求数据格式错误"))
		return false
	}
	return true
}

func consolePageParams(r *http.Request) (int, int) {
	current, _ := strconv.Atoi(r.URL.Query().Get("current"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	return current, size
}

func consoleClientIP(r *http.Request) string {
	if forwarded := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-For"), ",")[0]); forwarded != "" {
		return forwarded
	}
	if realIP := strings.TrimSpace(r.Header.Get("X-Real-IP")); realIP != "" {
		return realIP
	}
	host, _, found := strings.Cut(r.RemoteAddr, ":")
	if found {
		return host
	}
	return r.RemoteAddr
}

func (a *API) recordConsoleOperation(r *http.Request, operation string) {
	username := consoleIdentity(r).User.Username
	if username == "" {
		username = "anonymous"
	}
	_ = a.consoleStore.WriteLog(r.Context(), username, operation, r.Method+" "+r.URL.Path, consoleClientIP(r))
}

func (a *API) consoleLogin(w http.ResponseWriter, r *http.Request) {
	var request struct{ Username, Password string }
	if !decodeConsole(w, r, &request) {
		return
	}
	session, user, err := a.consoleStore.Login(r.Context(), request.Username, request.Password, 8*time.Hour)
	if err != nil {
		consoleError(w, http.StatusUnauthorized, err)
		return
	}
	_ = a.consoleStore.WriteLog(r.Context(), user.Username, "用户登录", r.Method+" "+r.URL.Path, consoleClientIP(r))
	consoleSuccess(w, map[string]any{"token": session.Token, "expiresAt": session.ExpiresAt, "user": user})
}

func (a *API) consoleUserInfo(w http.ResponseWriter, r *http.Request) {
	consoleSuccess(w, consoleIdentity(r).User)
}

func (a *API) consoleLogout(w http.ResponseWriter, r *http.Request) {
	identity := consoleIdentity(r)
	if err := a.consoleStore.RevokeSession(r.Context(), identity.Token); err != nil {
		consoleError(w, http.StatusUnauthorized, err)
		return
	}
	consoleSuccess(w, nil)
}

func (a *API) consoleDashboard(w http.ResponseWriter, r *http.Request) {
	stats, err := a.consoleStore.Dashboard(r.Context())
	if err != nil {
		consoleError(w, http.StatusInternalServerError, err)
		return
	}
	consoleSuccess(w, stats)
}

func (a *API) consoleVolcanicStationPage(w http.ResponseWriter, r *http.Request) {
	current, size := consolePageParams(r)
	page, err := a.consoleStore.VolcanicStationPage(r.Context(), current, size, r.URL.Query().Get("keyword"))
	consoleWriteResult(w, page, err)
}

func (a *API) consoleVolcanicStationList(w http.ResponseWriter, r *http.Request) {
	items, err := a.consoleStore.VolcanicStationList(r.Context())
	consoleWriteResult(w, items, err)
}

func (a *API) consoleVolcanicStationByID(w http.ResponseWriter, r *http.Request) {
	item, err := a.consoleStore.VolcanicStationByID(r.Context(), r.PathValue("id"))
	consoleWriteResult(w, item, err)
}

func (a *API) consoleCreateVolcanicStation(w http.ResponseWriter, r *http.Request) {
	var item console.VolcanicStation
	if !decodeConsole(w, r, &item) || !validateConsoleName(w, item.Title) {
		return
	}
	created, err := a.consoleStore.CreateVolcanicStation(r.Context(), item)
	if err == nil {
		a.recordConsoleOperation(r, "新增馆藏芯片批次")
	}
	consoleWriteResult(w, created, err)
}

func (a *API) consoleUpdateVolcanicStation(w http.ResponseWriter, r *http.Request) {
	var item console.VolcanicStation
	if !decodeConsole(w, r, &item) || !validateConsoleName(w, item.Title) {
		return
	}
	err := a.consoleStore.UpdateVolcanicStation(r.Context(), item)
	if err == nil {
		a.recordConsoleOperation(r, "编辑馆藏芯片批次")
	}
	consoleWriteResult(w, nil, err)
}

func (a *API) consoleDeleteVolcanicStation(w http.ResponseWriter, r *http.Request) {
	err := a.consoleStore.DeleteVolcanicStation(r.Context(), r.PathValue("id"))
	if err == nil {
		a.recordConsoleOperation(r, "删除馆藏芯片批次")
	}
	consoleWriteResult(w, nil, err)
}

func (a *API) consoleAirspaceCoordinatorPage(w http.ResponseWriter, r *http.Request) {
	current, size := consolePageParams(r)
	page, err := a.consoleStore.AirspaceCoordinatorPage(r.Context(), current, size, r.URL.Query().Get("keyword"))
	consoleWriteResult(w, page, err)
}

func (a *API) consoleAirspaceCoordinatorList(w http.ResponseWriter, r *http.Request) {
	items, err := a.consoleStore.AirspaceCoordinatorList(r.Context())
	consoleWriteResult(w, items, err)
}

func (a *API) consoleCreateAirspaceCoordinator(w http.ResponseWriter, r *http.Request) {
	var item console.AirspaceCoordinator
	if !decodeConsole(w, r, &item) || !validateConsoleName(w, item.Name) {
		return
	}
	created, err := a.consoleStore.CreateAirspaceCoordinator(r.Context(), item)
	if err == nil {
		a.recordConsoleOperation(r, "新增校准操作员")
	}
	consoleWriteResult(w, created, err)
}

func (a *API) consoleUpdateAirspaceCoordinator(w http.ResponseWriter, r *http.Request) {
	var item console.AirspaceCoordinator
	if !decodeConsole(w, r, &item) || !validateConsoleName(w, item.Name) {
		return
	}
	err := a.consoleStore.UpdateAirspaceCoordinator(r.Context(), item)
	if err == nil {
		a.recordConsoleOperation(r, "编辑校准操作员")
	}
	consoleWriteResult(w, nil, err)
}

func (a *API) consoleDeleteAirspaceCoordinator(w http.ResponseWriter, r *http.Request) {
	err := a.consoleStore.DeleteAirspaceCoordinator(r.Context(), r.PathValue("id"))
	if err == nil {
		a.recordConsoleOperation(r, "删除校准操作员")
	}
	consoleWriteResult(w, nil, err)
}

func (a *API) consoleMitigationProcedurePage(w http.ResponseWriter, r *http.Request) {
	current, size := consolePageParams(r)
	page, err := a.consoleStore.MitigationProcedurePage(r.Context(), current, size, r.URL.Query().Get("keyword"))
	consoleWriteResult(w, page, err)
}

func (a *API) consoleMitigationProcedureList(w http.ResponseWriter, r *http.Request) {
	items, err := a.consoleStore.MitigationProcedureList(r.Context())
	consoleWriteResult(w, items, err)
}

func (a *API) consoleCreateMitigationProcedure(w http.ResponseWriter, r *http.Request) {
	var item console.MitigationProcedure
	if !decodeConsole(w, r, &item) || !validateConsoleName(w, item.Name) {
		return
	}
	created, err := a.consoleStore.CreateMitigationProcedure(r.Context(), item)
	if err == nil {
		a.recordConsoleOperation(r, "新增修复方案")
	}
	consoleWriteResult(w, created, err)
}

func (a *API) consoleUpdateMitigationProcedure(w http.ResponseWriter, r *http.Request) {
	var item console.MitigationProcedure
	if !decodeConsole(w, r, &item) || !validateConsoleName(w, item.Name) {
		return
	}
	err := a.consoleStore.UpdateMitigationProcedure(r.Context(), item)
	if err == nil {
		a.recordConsoleOperation(r, "编辑观测配置")
	}
	consoleWriteResult(w, nil, err)
}

func (a *API) consoleDeleteMitigationProcedure(w http.ResponseWriter, r *http.Request) {
	err := a.consoleStore.DeleteMitigationProcedure(r.Context(), r.PathValue("id"))
	if err == nil {
		a.recordConsoleOperation(r, "删除观测配置")
	}
	consoleWriteResult(w, nil, err)
}

func (a *API) consoleClearanceOrderPage(w http.ResponseWriter, r *http.Request) {
	current, size := consolePageParams(r)
	page, err := a.consoleStore.ClearanceOrderPage(r.Context(), current, size)
	consoleWriteResult(w, page, err)
}

type consoleClearanceOrderRequest struct {
	VolcanicStationID     string  `json:"volcanic_stationId"`
	AirspaceProfileID     string  `json:"mitigation_procedureId"`
	AirspaceCoordinatorID *string `json:"airspace_coordinatorId"`
	ScheduledAt           string  `json:"scheduledAt"`
	Remark                string  `json:"remark"`
}

func (a *API) consoleCreateClearanceOrder(w http.ResponseWriter, r *http.Request) {
	var request consoleClearanceOrderRequest
	if !decodeConsole(w, r, &request) {
		return
	}
	appointment, err := parseConsoleTime(request.ScheduledAt)
	if err != nil {
		consoleError(w, http.StatusBadRequest, err)
		return
	}
	created, err := a.consoleStore.CreateClearanceOrder(r.Context(), console.ClearanceOrder{VolcanicStationID: request.VolcanicStationID, AirspaceProfileID: request.AirspaceProfileID, AirspaceCoordinatorID: request.AirspaceCoordinatorID, ScheduledAt: appointment, Remark: request.Remark})
	if err == nil {
		a.recordConsoleOperation(r, "创建浮标指令")
	}
	consoleWriteResult(w, created, err)
}

func (a *API) consoleUpdateClearanceOrderStatus(w http.ResponseWriter, r *http.Request) {
	var request struct {
		ID     string `json:"id"`
		Status int    `json:"status"`
	}
	if !decodeConsole(w, r, &request) {
		return
	}
	err := a.consoleStore.UpdateClearanceOrderStatus(r.Context(), request.ID, request.Status)
	if err == nil {
		a.recordConsoleOperation(r, "更新浮标指令状态")
	}
	consoleWriteResult(w, nil, err)
}

func (a *API) consolePlumeReportPage(w http.ResponseWriter, r *http.Request) {
	current, size := consolePageParams(r)
	page, err := a.consoleStore.PlumeReportPage(r.Context(), current, size, "")
	consoleWriteResult(w, page, err)
}

func (a *API) consolePlumeReportByVolcanicStation(w http.ResponseWriter, r *http.Request) {
	page, err := a.consoleStore.PlumeReportPage(r.Context(), 1, 100, r.PathValue("volcanic_stationId"))
	consoleWriteResult(w, page.Records, err)
}

func (a *API) consoleCreatePlumeReport(w http.ResponseWriter, r *http.Request) {
	var item console.PlumeReport
	if !decodeConsole(w, r, &item) {
		return
	}
	created, err := a.consoleStore.CreatePlumeReport(r.Context(), item)
	if err == nil {
		a.recordConsoleOperation(r, "新增声学回收记录")
	}
	consoleWriteResult(w, created, err)
}

func (a *API) consoleLogPage(w http.ResponseWriter, r *http.Request) {
	current, size := consolePageParams(r)
	page, err := a.consoleStore.LogPage(r.Context(), current, size)
	consoleWriteResult(w, page, err)
}

func consoleWriteResult(w http.ResponseWriter, data any, err error) {
	if err != nil {
		consoleError(w, http.StatusConflict, err)
		return
	}
	consoleSuccess(w, data)
}

func validateConsoleName(w http.ResponseWriter, name string) bool {
	if strings.TrimSpace(name) == "" {
		consoleError(w, http.StatusBadRequest, fmt.Errorf("名称不能为空"))
		return false
	}
	return true
}

func parseConsoleTime(value string) (*time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05"} {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			utc := parsed.UTC()
			return &utc, nil
		}
	}
	return nil, fmt.Errorf("计划处理时间格式错误")
}
