package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"yomi/internal/database"
)

const (
	livePath  = "/health/live"
	readyPath = "/health/ready"
)

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error apiError `json:"error"`
}

type healthResponse struct {
	Status string `json:"status"`
}

type handler struct {
	check   func(ctx context.Context) error
	timeout time.Duration
	logger  *slog.Logger
}

// NewHandler creates the infrastructure API. check must honor its context.
// Logs include safe database failure classifications, never raw causes or request
// content. Responses deliberately exclude internal diagnostics.
func NewHandler(check func(context.Context) error, timeout time.Duration, logger *slog.Logger) http.Handler {
	h := &handler{
		check:   check,
		timeout: timeout,
		logger:  logger,
	}

	mux := http.NewServeMux()
	h.handleGet(mux, livePath, h.live)
	h.handleGet(mux, readyPath, h.ready)
	mux.HandleFunc("/", h.notFound)

	return mux
}

func (h *handler) handleGet(mux *http.ServeMux, path string, next http.HandlerFunc) {
	mux.HandleFunc("GET "+path, next)
	mux.HandleFunc(path, h.methodNotAllowed)
}

func (h *handler) live(w http.ResponseWriter, _ *http.Request) {
	h.writeOK(w)
}

func (h *handler) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	if err := h.check(ctx); err != nil {
		h.logger.LogAttrs(r.Context(), slog.LevelWarn, "database readiness check failed", database.ErrorAttributes(err)...)
		h.writeError(w, http.StatusServiceUnavailable, "not_ready", "Database unavailable; retry shortly.")
		return
	}

	h.writeOK(w)
}

func (h *handler) methodNotAllowed(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Allow", "GET, HEAD")
	h.writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET or HEAD for this endpoint.")
}

func (h *handler) notFound(w http.ResponseWriter, _ *http.Request) {
	h.writeError(w, http.StatusNotFound, "not_found", "Endpoint not found.")
}

func (h *handler) writeOK(w http.ResponseWriter) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"}, h.logger)
}

func (h *handler) writeError(w http.ResponseWriter, status int, code, message string) {
	body := errorResponse{Error: apiError{Code: code, Message: message}}
	writeJSON(w, status, body, h.logger)
}

func writeJSON(w http.ResponseWriter, status int, body any, logger *slog.Logger) {
	data, err := json.Marshal(body)

	if err != nil {
		// Only server-owned response types reach this boundary; no input is logged.
		logger.Error("serialize API response")
		status = http.StatusInternalServerError
		data = []byte(`{"error":{"code":"internal_error","message":"Unable to complete request."}}`)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)

	if _, err := w.Write(append(data, '\n')); err != nil {
		logger.Debug("write API response failed")
	}
}
