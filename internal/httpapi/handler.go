package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error apiError `json:"error"`
}

// NewHandler creates the infrastructure API. check must honor its context.
// Database causes and request content are deliberately excluded from logs/responses.
func NewHandler(check func(context.Context) error, timeout time.Duration, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	write := func(w http.ResponseWriter, status int, body any) {
		writeJSON(w, status, body, logger)
	}
	live := func(w http.ResponseWriter, r *http.Request) {
		write(w, http.StatusOK, map[string]string{"status": "ok"})
	}
	ready := func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		if err := check(ctx); err != nil {
			logger.Warn("database readiness check failed")
			write(w, http.StatusServiceUnavailable, errorResponse{
				Error: apiError{Code: "not_ready", Message: "Database unavailable; retry shortly."},
			})
			return
		}
		write(w, http.StatusOK, map[string]string{"status": "ok"})
	}
	mux.HandleFunc("GET /health/live", live)
	mux.HandleFunc("GET /health/ready", ready)
	for _, path := range []string{"/health/live", "/health/ready"} {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Allow", "GET, HEAD")
			write(w, http.StatusMethodNotAllowed, errorResponse{
				Error: apiError{Code: "method_not_allowed", Message: "Use GET or HEAD for this endpoint."},
			})
		})
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		write(w, http.StatusNotFound, errorResponse{
			Error: apiError{Code: "not_found", Message: "Endpoint not found."},
		})
	})
	return mux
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
