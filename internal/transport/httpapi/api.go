package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/dmitryapareev/marsgrid/internal/app"
	"github.com/dmitryapareev/marsgrid/internal/storage"
)

type API struct {
	service *app.Service
	logger  *slog.Logger
	mux     *http.ServeMux
}

func New(service *app.Service, logger *slog.Logger) http.Handler {
	a := &API{service: service, logger: logger, mux: http.NewServeMux()}
	a.routes()
	return a.logging(a.mux)
}
func (a *API) routes() {
	a.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		write(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	a.mux.HandleFunc("POST /api/v1/colonies", a.createColony)
	a.mux.HandleFunc("GET /api/v1/colonies", a.listColonies)
	a.mux.HandleFunc("GET /api/v1/colonies/{id}", a.getColony)
	a.mux.HandleFunc("GET /api/v1/colonies/{id}/systems", a.listSystems)
	a.mux.HandleFunc("GET /api/v1/colonies/{id}/resources", a.listResources)
	a.mux.HandleFunc("POST /api/v1/colonies/{id}/simulations", a.createRun)
	a.mux.HandleFunc("GET /api/v1/simulations/{id}", a.getRun)
	a.mux.HandleFunc("POST /api/v1/simulations/{id}/run", a.run)
	a.mux.HandleFunc("POST /api/v1/simulations/{id}/pause", a.pause)
	a.mux.HandleFunc("POST /api/v1/simulations/{id}/failures", a.failure)
	a.mux.HandleFunc("GET /api/v1/simulations/{id}/events", a.events)
	a.mux.HandleFunc("POST /api/v1/simulations/{id}/snapshots", a.createSnapshot)
	a.mux.HandleFunc("GET /api/v1/simulations/{id}/snapshots", a.snapshots)
	a.mux.HandleFunc("POST /api/v1/systems/{id}/recover", a.recover)
}
func (a *API) createColony(w http.ResponseWriter, r *http.Request) {
	var v struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &v) {
		return
	}
	c, err := a.service.CreateColony(r.Context(), v.Name)
	respond(w, c, err, http.StatusCreated)
}
func (a *API) listColonies(w http.ResponseWriter, r *http.Request) {
	v, err := a.service.ListColonies(r.Context())
	respond(w, v, err, http.StatusOK)
}
func (a *API) getColony(w http.ResponseWriter, r *http.Request) {
	v, err := a.service.GetColony(r.Context(), r.PathValue("id"))
	respond(w, v, err, http.StatusOK)
}
func (a *API) listSystems(w http.ResponseWriter, r *http.Request) {
	v, err := a.service.ListSystems(r.Context(), r.PathValue("id"))
	respond(w, v, err, http.StatusOK)
}
func (a *API) listResources(w http.ResponseWriter, r *http.Request) {
	v, err := a.service.ListResources(r.Context(), r.PathValue("id"))
	respond(w, v, err, http.StatusOK)
}
func (a *API) createRun(w http.ResponseWriter, r *http.Request) {
	v, err := a.service.CreateRun(r.Context(), r.PathValue("id"))
	respond(w, v, err, http.StatusCreated)
}
func (a *API) getRun(w http.ResponseWriter, r *http.Request) {
	v, err := a.service.GetRun(r.Context(), r.PathValue("id"))
	respond(w, v, err, http.StatusOK)
}
func (a *API) run(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Hours int64 `json:"hours"`
	}
	if !decode(w, r, &req) {
		return
	}
	v, err := a.service.Run(r.Context(), r.PathValue("id"), req.Hours)
	respond(w, v, err, http.StatusOK)
}
func (a *API) pause(w http.ResponseWriter, r *http.Request) {
	v, err := a.service.Pause(r.Context(), r.PathValue("id"))
	respond(w, v, err, http.StatusOK)
}
func (a *API) failure(w http.ResponseWriter, r *http.Request) {
	var req app.FailureRequest
	if !decode(w, r, &req) {
		return
	}
	err := a.service.ApplyFailure(r.Context(), r.PathValue("id"), req)
	respond(w, map[string]string{"status": "accepted"}, err, http.StatusAccepted)
}
func (a *API) recover(w http.ResponseWriter, r *http.Request) {
	err := a.service.RecoverSystem(r.Context(), r.PathValue("id"))
	respond(w, map[string]string{"status": "recovered"}, err, http.StatusOK)
}
func (a *API) events(w http.ResponseWriter, r *http.Request) {
	v, err := a.service.ListEvents(r.Context(), r.PathValue("id"))
	respond(w, v, err, http.StatusOK)
}
func (a *API) createSnapshot(w http.ResponseWriter, r *http.Request) {
	v, err := a.service.CreateSnapshot(r.Context(), r.PathValue("id"))
	respond(w, v, err, http.StatusCreated)
}
func (a *API) snapshots(w http.ResponseWriter, r *http.Request) {
	v, err := a.service.ListSnapshots(r.Context(), r.PathValue("id"))
	respond(w, v, err, http.StatusOK)
}
func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "request body is invalid")
		return false
	}
	return true
}
func respond(w http.ResponseWriter, v any, err error, status int) {
	if err == nil {
		write(w, status, v)
		return
	}
	switch {
	case errors.Is(err, storage.ErrNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", "resource was not found")
	case errors.Is(err, app.ErrInvalid):
		writeError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "request arguments are invalid")
	default:
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
	}
}
func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, code, message string) {
	write(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}
func (a *API) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.logger.InfoContext(r.Context(), "http_request", "method", r.Method, "path", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
