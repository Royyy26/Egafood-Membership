package httpx

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"egafood-membership/backend/internal/platform/logx"
)

var reqIDPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{8,64}$`)

type clientKey struct{}

// Client berisi data permintaan yang dicatat di audit log.
type Client struct {
	IP        string
	UserAgent string
	RequestID string
}

func ClientFrom(ctx context.Context) Client {
	c, _ := ctx.Value(clientKey{}).(Client)
	return c
}

// RequestContext menetapkan request_id (dari BFF bila formatnya sah) dan data klien.
// IP klien asli dikirim BFF lewat X-Forwarded-For; hanya dipercaya bila TrustProxy aktif.
func RequestContext(trustProxy bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get("X-Request-ID")
			if !reqIDPattern.MatchString(id) {
				id = uuid.NewString()
			}
			w.Header().Set("X-Request-ID", id)
			ip, _, _ := net.SplitHostPort(r.RemoteAddr)
			if trustProxy {
				if f := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-For"), ",")[0]); net.ParseIP(f) != nil {
					ip = f
				}
			}
			ua := r.UserAgent()
			if len(ua) > 400 {
				ua = ua[:400]
			}
			ctx := logx.WithRequestID(r.Context(), id)
			ctx = context.WithValue(ctx, clientKey{}, Client{IP: ip, UserAgent: ua, RequestID: id})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(c int) { s.status = c; s.ResponseWriter.WriteHeader(c) }

// AccessLog mencatat satu baris per permintaan (tanpa body, tanpa header rahasia).
func AccessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		slog.InfoContext(r.Context(), "http", "method", r.Method, "path", r.URL.Path, "status", sw.status,
			"ms", time.Since(start).Milliseconds())
	})
}

// Recover mengubah panic menjadi INTERNAL_ERROR.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				slog.ErrorContext(r.Context(), "panic", "panic", p)
				Fail(w, r, E(500, "INTERNAL_ERROR", "panic"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// SecurityHeaders untuk respons API (dokumen 17 §8.4).
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

// RateLimiter: jendela tetap per menit per kunci (IP + rute). Satu instans API; bila API dijalankan
// lebih dari satu instans, batas ini per instans (dicatat di dokumen 21 §8).
type RateLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   map[string]*bucket
	now    func() time.Time
}

type bucket struct {
	start time.Time
	n     int
}

func NewRateLimiter(perMinute int) *RateLimiter {
	return &RateLimiter{limit: perMinute, window: time.Minute, hits: map[string]*bucket{}, now: time.Now}
}

func (l *RateLimiter) allow(key string) (bool, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	b := l.hits[key]
	if b == nil || now.Sub(b.start) >= l.window {
		if len(l.hits) > 50000 { // batas memori
			l.hits = map[string]*bucket{}
		}
		l.hits[key] = &bucket{start: now, n: 1}
		return true, 0
	}
	if b.n >= l.limit {
		return false, int(l.window.Seconds() - now.Sub(b.start).Seconds() + 1)
	}
	b.n++
	return true, 0
}

// Middleware membatasi per IP klien dan path.
func (l *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ok, retry := l.allow(ClientFrom(r.Context()).IP + "|" + r.URL.Path)
		if !ok {
			Fail(w, r, RateLimited("RATE_LIMITED", retry))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// IntQuery membaca parameter bilangan bulat dengan batas; nilai tidak sah → VALIDATION_FAILED.
func IntQuery(r *http.Request, name string, def, min, max int) (int, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < min || n > max {
		return 0, invalid(name, "OUT_OF_RANGE")
	}
	return n, nil
}

// PageMeta untuk pagination offset (dokumen 19 §2).
type PageMeta struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
}

// Page membaca page dan page_size (≤ 100).
func Page(r *http.Request) (page, size int, err error) {
	if page, err = IntQuery(r, "page", 1, 1, 1_000_000); err != nil {
		return
	}
	size, err = IntQuery(r, "page_size", 25, 1, 100)
	return
}
