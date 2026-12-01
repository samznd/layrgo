// Package httpx holds the HTTP plumbing shared by every module: the server,
// request logging, JSON error responses and the auth hook.
package httpx

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

// NewServer returns a server with timeouts. http.ListenAndServe sets none.
func NewServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

// LogRequests logs one line per request.
func LogRequests(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Info("request", "method", r.Method, "path", r.URL.Path,
			"status", rec.status, "duration", time.Since(start))
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// errorBody matches the contract's Error schema.
type errorBody struct {
	Message string `json:"message"`
}

// WriteError writes a JSON error with a message that is safe to show users.
func WriteError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorBody{Message: message})
}

// RequestErrorHandler answers requests the generated code could not parse
// (bad JSON, a malformed path parameter) with a 400 and no internal details.
func RequestErrorHandler(log *slog.Logger) func(http.ResponseWriter, *http.Request, error) {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		log.Info("bad request", "path", r.URL.Path, "error", err)
		WriteError(w, http.StatusBadRequest, "the request is invalid")
	}
}

// ResponseErrorHandler answers unexpected handler errors with a 500. The
// error is logged, never sent to the client.
func ResponseErrorHandler(log *slog.Logger) func(http.ResponseWriter, *http.Request, error) {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		log.Error("request failed", "path", r.URL.Path, "error", err)
		WriteError(w, http.StatusInternalServerError, "something went wrong")
	}
}
