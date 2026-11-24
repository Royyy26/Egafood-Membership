// Package httpx: envelope respons, error berkode (dokumen 19 §2 dan §4), dekode JSON ketat, dan middleware.
package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"egafood-membership/backend/internal/platform/logx"
)

// Error adalah error dengan kode dari katalog dokumen 19 §4. Message untuk log, bukan untuk layar.
type Error struct {
	Status     int
	Code       string
	Message    string
	Details    map[string]any
	RetryAfter int // detik, untuk 429
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

func E(status int, code, msg string) *Error { return &Error{Status: status, Code: code, Message: msg} }

func (e *Error) With(k string, v any) *Error {
	if e.Details == nil {
		e.Details = map[string]any{}
	}
	e.Details[k] = v
	return e
}

var (
	ErrAuthRequired = func() *Error { return E(401, "AUTH_REQUIRED", "token tidak ada") }
	ErrAuthInvalid  = func(msg string) *Error { return E(401, "AUTH_INVALID", msg) }
	ErrForbidden    = func(msg string) *Error { return E(403, "FORBIDDEN", msg) }
	ErrNotFound     = func() *Error { return E(404, "NOT_FOUND", "tidak ditemukan") }
	ErrConflict     = func(msg string) *Error { return E(409, "STATE_CONFLICT", msg) }
)

// RateLimited membuat error 429 dengan Retry-After.
func RateLimited(code string, seconds int) *Error {
	if seconds < 1 {
		seconds = 1
	}
	return &Error{Status: 429, Code: code, Message: "terlalu sering", RetryAfter: seconds}
}

// Fields mengumpulkan kesalahan per kolom untuk VALIDATION_FAILED (details.fields).
type Fields map[string]string

func (f Fields) Add(field, code string) {
	if _, ok := f[field]; !ok {
		f[field] = code
	}
}

func (f Fields) Err() error {
	if len(f) == 0 {
		return nil
	}
	return &Error{Status: 422, Code: "VALIDATION_FAILED", Message: "input tidak valid", Details: map[string]any{"fields": map[string]string(f)}}
}

// Data menulis {"data": v} atau {"data": v, "meta": m}.
func Data(w http.ResponseWriter, status int, v any, meta any) {
	body := map[string]any{"data": v}
	if meta != nil {
		body["meta"] = meta
	}
	JSON(w, status, body)
}

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func NoContent(w http.ResponseWriter) { w.WriteHeader(http.StatusNoContent) }

// Fail menulis ErrorEnvelope. Error yang bukan *Error menjadi INTERNAL_ERROR dan dicatat di log.
func Fail(w http.ResponseWriter, r *http.Request, err error) {
	var he *Error
	if !errors.As(err, &he) {
		slog.ErrorContext(r.Context(), "kesalahan tak terduga", "err", err, "path", r.URL.Path)
		he = E(500, "INTERNAL_ERROR", "kesalahan tak terduga")
	} else if he.Status >= 500 {
		slog.ErrorContext(r.Context(), "kesalahan server", "err", err, "path", r.URL.Path)
	}
	if he.RetryAfter > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(he.RetryAfter))
	}
	e := map[string]any{"code": he.Code, "message": he.Message}
	if len(he.Details) > 0 {
		e["details"] = he.Details
	}
	JSON(w, he.Status, map[string]any{"error": e, "request_id": logx.RequestID(r.Context())})
}

const maxBody = 1 << 20

// Decode membaca satu objek JSON. Kolom tak dikenal ditolak (additionalProperties: false di kontrak).
func Decode(r *http.Request, v any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		var ute *json.UnmarshalTypeError
		switch {
		case errors.Is(err, io.EOF):
			return invalid("body", "REQUIRED")
		case errors.As(err, &ute):
			return invalid(ute.Field, "INVALID_TYPE")
		default:
			return invalid("body", "INVALID_JSON").With("reason", fmt.Sprint(err))
		}
	}
	if dec.More() {
		return invalid("body", "INVALID_JSON")
	}
	return nil
}

// DecodeOptional seperti Decode, tetapi body kosong diperbolehkan.
func DecodeOptional(r *http.Request, v any) error {
	if r.ContentLength == 0 {
		return nil
	}
	return Decode(r, v)
}

func invalid(field, code string) *Error {
	return &Error{Status: 422, Code: "VALIDATION_FAILED", Message: "input tidak valid",
		Details: map[string]any{"fields": map[string]string{field: code}}}
}

// Handler adalah handler yang mengembalikan error; Wrap mengubahnya menjadi http.HandlerFunc.
type Handler func(w http.ResponseWriter, r *http.Request) error

func Wrap(h Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			Fail(w, r, err)
		}
	}
}
