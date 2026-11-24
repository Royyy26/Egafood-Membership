// Package logx menyiapkan log terstruktur (log/slog, JSON) dengan request_id dari context (dokumen 17 §9).
package logx

import (
	"context"
	"log/slog"
	"os"
	"strings"
)

type ctxKey struct{}

// New membuat logger JSON ke stdout.
func New(level string) *slog.Logger {
	var l slog.Level
	switch strings.ToLower(level) {
	case "debug":
		l = slog.LevelDebug
	case "warn":
		l = slog.LevelWarn
	case "error":
		l = slog.LevelError
	default:
		l = slog.LevelInfo
	}
	return slog.New(&ctxHandler{slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: l})})
}

// WithRequestID menyimpan request_id agar ikut di setiap log dalam permintaan itu.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// RequestID mengambil request_id dari context ("" bila tidak ada).
func RequestID(ctx context.Context) string {
	v, _ := ctx.Value(ctxKey{}).(string)
	return v
}

type ctxHandler struct{ slog.Handler }

func (h *ctxHandler) Handle(ctx context.Context, r slog.Record) error {
	if id := RequestID(ctx); id != "" {
		r.AddAttrs(slog.String("request_id", id))
	}
	return h.Handler.Handle(ctx, r)
}

func (h *ctxHandler) WithAttrs(a []slog.Attr) slog.Handler {
	return &ctxHandler{h.Handler.WithAttrs(a)}
}
func (h *ctxHandler) WithGroup(n string) slog.Handler { return &ctxHandler{h.Handler.WithGroup(n)} }
