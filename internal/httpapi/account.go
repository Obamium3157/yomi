package httpapi

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"time"

	"yomi/internal/account"
	"yomi/internal/database"
	"yomi/internal/database/dbsql"
)

const sessionCookie = "yomi_session"

type AccountOptions struct {
	Service      *account.Service
	Queries      *dbsql.Queries
	PublicOrigin string
	SetupToken   string
	Timeout      time.Duration
}

type accountHandler struct {
	*handler
	options AccountOptions
}

type sessionResponse struct {
	Account   account.Profile `json:"account"`
	CSRFToken string          `json:"csrf_token"`
}

type credentials struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// NewAccountHandler adds the account boundary to the public health handler.
// All /api/ operations pass a bounded context; protected routes additionally
// require a live session, with exact-origin and token checks for mutations.
func NewAccountHandler(check func(context.Context) error, options AccountOptions, logger *slog.Logger) http.Handler {
	h := &accountHandler{
		handler: &handler{check: check, timeout: options.Timeout, logger: logger},
		options: options,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/setup", h.setupStatus)
	mux.Handle("POST /api/setup", h.sameOrigin(http.HandlerFunc(h.setup)))
	mux.Handle("POST /api/login", h.sameOrigin(http.HandlerFunc(h.login)))
	mux.Handle("GET /api/session", h.authenticated(h.session))
	mux.Handle("POST /api/logout", h.authenticated(h.logout))
	mux.Handle("GET /api/preferences", h.authenticated(h.preferences))
	mux.Handle("PUT /api/preferences", h.authenticated(h.savePreferences))
	mux.Handle("GET /api/languages", h.authenticated(h.languages))
	// Unknown API paths also require authentication and mutation protection.
	mux.Handle("/api/", h.authenticated(func(w http.ResponseWriter, r *http.Request, _ account.Profile, _ string) {
		h.notFound(w, r)
	}))

	root := http.NewServeMux()
	root.Handle("/api/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), options.Timeout)
		defer cancel()
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r.WithContext(ctx))
	}))
	root.Handle("/", NewHandler(check, options.Timeout, logger))
	return root
}

func (h *accountHandler) sameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != h.options.PublicOrigin ||
			r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			h.writeError(w, http.StatusForbidden, "csrf_failed", "Send this request from the configured application origin.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *accountHandler) authenticated(next func(http.ResponseWriter, *http.Request, account.Profile, string)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			h.failure(w, r, account.ErrUnauthorized)
			return
		}
		p, err := h.options.Service.Authenticate(r.Context(), cookie.Value)
		if err != nil {
			h.failure(w, r, err)
			return
		}
		call := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next(w, r, p, cookie.Value)
		})
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			call.ServeHTTP(w, r)
			return
		}
		csrf := account.CSRFToken(cookie.Value)
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(csrf)) != 1 {
			h.writeError(w, http.StatusForbidden, "csrf_failed", "Refresh the session and supply its CSRF token.")
			return
		}
		h.sameOrigin(call).ServeHTTP(w, r)
	})
}

func (h *accountHandler) setupStatus(w http.ResponseWriter, r *http.Request) {
	closed, err := h.options.Service.SetupClosed(r.Context())
	if err != nil {
		h.failure(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		SetupRequired bool `json:"setup_required"`
	}{SetupRequired: !closed}, h.logger)
}

func (h *accountHandler) setup(w http.ResponseWriter, r *http.Request) {
	closed, err := h.options.Service.SetupClosed(r.Context())
	if err != nil {
		h.failure(w, r, err)
		return
	}
	if closed {
		h.failure(w, r, account.ErrSetupClosed)
		return
	}
	if h.options.SetupToken == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Setup-Token")), []byte(h.options.SetupToken)) != 1 {
		h.writeError(w, http.StatusForbidden, "setup_forbidden", "Setup requires the administrator's configured setup token.")
		return
	}
	if !h.takeAttempt(w, r) {
		return
	}
	var input struct {
		Login    string `json:"login"`
		Password string `json:"password"`
		Timezone string `json:"timezone"`
	}
	if !h.decode(w, r, &input) {
		return
	}
	for _, err := range []error{account.ValidateLogin(input.Login), account.ValidatePassword(input.Password), account.ValidateTimezone(input.Timezone)} {
		if err != nil {
			h.writeError(w, http.StatusBadRequest, "invalid_input", err.Error())
			return
		}
	}
	if err := h.options.Service.Setup(r.Context(), input.Login, input.Password, input.Timezone); err != nil {
		h.failure(w, r, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *accountHandler) login(w http.ResponseWriter, r *http.Request) {
	if !h.takeAttempt(w, r) {
		return
	}
	var input credentials
	if !h.decode(w, r, &input) {
		return
	}
	s, err := h.options.Service.Login(r.Context(), input.Login, input.Password)
	if err != nil {
		h.failure(w, r, err)
		return
	}
	cookie := h.cookie(s.Token)
	cookie.MaxAge = int(account.SessionLifetime.Seconds())
	cookie.Expires = s.ExpiresAt
	http.SetCookie(w, cookie)
	h.writeSession(w, s.Profile, s.Token)
}

func (h *accountHandler) session(w http.ResponseWriter, _ *http.Request, p account.Profile, token string) {
	h.writeSession(w, p, token)
}

func (h *accountHandler) writeSession(w http.ResponseWriter, p account.Profile, token string) {
	writeJSON(w, http.StatusOK, sessionResponse{Account: p, CSRFToken: account.CSRFToken(token)}, h.logger)
}

func (h *accountHandler) logout(w http.ResponseWriter, r *http.Request, _ account.Profile, token string) {
	if err := h.options.Service.Logout(r.Context(), token); err != nil {
		h.failure(w, r, err)
		return
	}
	cookie := h.cookie("")
	cookie.MaxAge = -1
	cookie.Expires = time.Unix(1, 0)
	http.SetCookie(w, cookie)
	w.WriteHeader(http.StatusNoContent)
}

func (h *accountHandler) cookie(value string) *http.Cookie {
	return &http.Cookie{
		Name:     sessionCookie,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		Secure:   strings.HasPrefix(h.options.PublicOrigin, "https://"),
		SameSite: http.SameSiteStrictMode,
	}
}

func (h *accountHandler) preferences(w http.ResponseWriter, _ *http.Request, p account.Profile, _ string) {
	writeJSON(w, http.StatusOK, struct {
		Timezone string `json:"timezone"`
	}{Timezone: p.Timezone}, h.logger)
}

func (h *accountHandler) savePreferences(w http.ResponseWriter, r *http.Request, _ account.Profile, _ string) {
	var input struct {
		Timezone string `json:"timezone"`
	}
	if !h.decode(w, r, &input) {
		return
	}
	if err := account.ValidateTimezone(input.Timezone); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid_input", err.Error())
		return
	}
	p, err := h.options.Service.SetTimezone(r.Context(), input.Timezone)
	if err != nil {
		h.failure(w, r, err)
		return
	}
	h.preferences(w, r, p, "")
}

func (h *accountHandler) languages(w http.ResponseWriter, r *http.Request, _ account.Profile, _ string) {
	rows, err := h.options.Queries.ListLanguages(r.Context())
	if err != nil {
		h.failure(w, r, err)
		return
	}
	type language struct {
		ID                 string          `json:"id"`
		Name               string          `json:"name"`
		BCP47Tag           *string         `json:"bcp47_tag"`
		Direction          string          `json:"direction"`
		AnalyzerKey        string          `json:"analyzer_key"`
		AnalyzerConfig     json.RawMessage `json:"analyzer_config"`
		DefaultWritingMode string          `json:"default_writing_mode"`
	}
	result := make([]language, 0, len(rows))
	for _, row := range rows {
		var tag *string
		if row.Bcp47Tag.Valid {
			tag = &row.Bcp47Tag.String
		}
		result = append(result, language{
			ID:                 row.ID,
			Name:               row.Name,
			BCP47Tag:           tag,
			Direction:          row.Direction,
			AnalyzerKey:        row.AnalyzerKey,
			AnalyzerConfig:     row.AnalyzerConfig,
			DefaultWritingMode: row.DefaultWritingMode,
		})
	}
	writeJSON(w, http.StatusOK, result, h.logger)
}

func (h *accountHandler) decode(w http.ResponseWriter, r *http.Request, target any) bool {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		h.writeError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Use application/json.")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid_input", "Supply a JSON object with the documented fields (maximum 4096 bytes).")
		return false
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		h.writeError(w, http.StatusBadRequest, "invalid_input", "Supply exactly one JSON object.")
		return false
	}
	return true
}

func (h *accountHandler) takeAttempt(w http.ResponseWriter, r *http.Request) bool {
	if err := h.options.Service.TakeLoginAttempt(r.Context()); err != nil {
		h.failure(w, r, err)
		return false
	}
	return true
}

func (h *accountHandler) failure(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, account.ErrSetupClosed):
		h.writeError(w, http.StatusConflict, "setup_closed", "The account already exists; log in or use administrator recovery.")
	case errors.Is(err, account.ErrUnauthorized):
		h.writeError(w, http.StatusUnauthorized, "unauthorized", "Log in with valid credentials.")
	case errors.Is(err, account.ErrRateLimited):
		w.Header().Set("Retry-After", "300")
		h.writeError(w, http.StatusTooManyRequests, "rate_limited", "Too many login attempts; retry in five minutes.")
	default:
		h.logger.LogAttrs(r.Context(), slog.LevelError, "account API operation failed", database.ErrorAttributes(err)...)
		h.writeError(w, http.StatusServiceUnavailable, "unavailable", "Unable to complete request; retry shortly.")
	}
}
