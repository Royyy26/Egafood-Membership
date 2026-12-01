package notify

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"egafood-membership/backend/internal/platform/config"
)

// Push: satu pesan ke satu token perangkat.
type Push struct {
	Token string
	Title string
	Body  string
	Data  map[string]string
}

// Pusher: adapter pengirim push (I6-2), dipilih dari PUSH_SENDER.
type Pusher interface {
	Send(ctx context.Context, p Push) error
}

// ErrTokenInvalid: token tidak lagi terdaftar di FCM; token dihapus dari perangkat.
var ErrTokenInvalid = errors.New("token push tidak berlaku")

func NewPusher(cfg *config.Config) (Pusher, error) {
	switch cfg.PushSender {
	case "fcm":
		return newFCM(cfg.FCMCredentialsFile)
	default:
		return logPusher{}, nil
	}
}

// logPusher: hanya mencatat (dev/staging). Token tidak ditulis utuh.
type logPusher struct{}

func (logPusher) Send(_ context.Context, p Push) error {
	slog.Info("push (log)", "token", mask(p.Token), "title", p.Title, "body", p.Body, "data", p.Data)
	return nil
}

func mask(t string) string {
	if len(t) <= 8 {
		return "***"
	}
	return t[:4] + "…" + t[len(t)-4:]
}

// ---- FCM HTTP v1 ----

const (
	fcmScope   = "https://www.googleapis.com/auth/firebase.messaging"
	fcmBaseURL = "https://fcm.googleapis.com/v1/projects/"
)

type fcmPusher struct {
	project  string
	email    string
	key      *rsa.PrivateKey
	tokenURI string
	http     *http.Client

	mu      sync.Mutex
	access  string
	expires time.Time
}

// newFCM membaca berkas akun layanan Firebase (JSON dari konsol Google Cloud). Isinya tidak pernah dicatat.
func newFCM(path string) (*fcmPusher, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("FCM_CREDENTIALS_FILE tidak bisa dibaca: %w", err)
	}
	var c struct {
		Type       string `json:"type"`
		ProjectID  string `json:"project_id"`
		Email      string `json:"client_email"`
		PrivateKey string `json:"private_key"`
		TokenURI   string `json:"token_uri"`
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, errors.New("FCM_CREDENTIALS_FILE bukan JSON akun layanan")
	}
	if c.Type != "service_account" || c.ProjectID == "" || c.Email == "" || c.PrivateKey == "" || c.TokenURI == "" {
		return nil, errors.New("FCM_CREDENTIALS_FILE tidak lengkap (perlu project_id, client_email, private_key, token_uri)")
	}
	u, err := url.Parse(c.TokenURI)
	if err != nil || u.Scheme != "https" {
		return nil, errors.New("token_uri akun layanan harus https")
	}
	key, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(c.PrivateKey))
	if err != nil {
		return nil, errors.New("private_key akun layanan tidak sah")
	}
	return &fcmPusher{project: c.ProjectID, email: c.Email, key: key, tokenURI: c.TokenURI,
		http: &http.Client{Timeout: 15 * time.Second}}, nil
}

// token: access token OAuth 2.0 dari JWT akun layanan, disimpan sampai 5 menit sebelum habis.
func (f *fcmPusher) token(ctx context.Context) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.access != "" && time.Now().Before(f.expires.Add(-5*time.Minute)) {
		return f.access, nil
	}
	now := time.Now()
	assertion, err := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iss": f.email, "scope": fcmScope, "aud": f.tokenURI, "iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
	}).SignedString(f.key)
	if err != nil {
		return "", err
	}
	form := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"}, "assertion": {assertion}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.tokenURI, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := f.http.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	var out struct {
		Access    string `json:"access_token"`
		ExpiresIn int64  `json:"expires_in"`
	}
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("token FCM ditolak: HTTP %d", res.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&out); err != nil || out.Access == "" {
		return "", errors.New("respons token FCM tidak sah")
	}
	f.access, f.expires = out.Access, now.Add(time.Duration(out.ExpiresIn)*time.Second)
	return f.access, nil
}

func (f *fcmPusher) Send(ctx context.Context, p Push) error {
	tok, err := f.token(ctx)
	if err != nil {
		return err
	}
	body, err := json.Marshal(map[string]any{"message": map[string]any{
		"token":        p.Token,
		"notification": map[string]string{"title": p.Title, "body": p.Body},
		"data":         p.Data,
		"android":      map[string]any{"priority": "HIGH"},
	}})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fcmBaseURL+url.PathEscape(f.project)+"/messages:send",
		bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	res, err := f.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusOK {
		return nil
	}
	var e struct {
		Error struct {
			Status  string `json:"status"`
			Details []struct {
				ErrorCode string `json:"errorCode"`
			} `json:"details"`
		} `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&e)
	for _, d := range e.Error.Details {
		if d.ErrorCode == "UNREGISTERED" {
			return ErrTokenInvalid
		}
	}
	if res.StatusCode == http.StatusNotFound {
		return ErrTokenInvalid
	}
	if res.StatusCode == http.StatusUnauthorized {
		f.mu.Lock()
		f.access = ""
		f.mu.Unlock()
	}
	return fmt.Errorf("FCM menolak pesan: HTTP %d %s", res.StatusCode, e.Error.Status)
}
