// Package promotions: Info & Promosi di Beranda aplikasi member dan nomor layanan member (V-4, dokumen 48 §10).
// Admin mengelola item BANNER (karusel bergambar) dan INFO (kartu info); member hanya melihat item ACTIVE dalam
// periode tayang. Gambar disimpan seperti gambar reward: jenis dibaca dari isi berkas, nama acak, alamat publik
// hanya untuk item aktif.
package promotions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/members"
	"egafood-membership/backend/internal/platform/blob"
	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

const (
	imagePrefix   = "promotion/"
	maxImageBytes = 5 << 20 // sama dengan gambar reward
	entity        = "promotion"
)

var (
	imageTypes = []string{"image/jpeg", "image/png", "image/webp"}
	imageName  = regexp.MustCompile(`^[a-f0-9]{32}$`)
	kinds      = []string{"BANNER", "INFO"}
	statuses   = []string{"DRAFT", "ACTIVE", "INACTIVE"}
)

type imageStore interface {
	Write(key string, data []byte) error
	Open(key string) (io.ReadSeekCloser, error)
	Delete(key string) error
}

type Service struct {
	pool         *pgxpool.Pool
	adm          *admin.Service
	mem          *members.Service
	store        imageStore
	imgBase      string // alamat dasar gambar publik, berakhiran "/"
	publicPerMin int
	now          func() time.Time
}

func New(pool *pgxpool.Pool, adm *admin.Service, mem *members.Service, cfg *config.Config) (*Service, error) {
	s := &Service{pool: pool, adm: adm, mem: mem, now: time.Now, publicPerMin: cfg.AuthRateLimitPerMin}
	if cfg.BlobDir != "" {
		d, err := blob.NewDisk(cfg.BlobDir, cfg.BlobBaseURL, cfg.JWTSigningKey)
		if err != nil {
			return nil, err
		}
		s.store = d
		// Gambar publik di /promotion-images, satu tingkat di atas alamat blob (BLOB_BASE_URL = <api>/api/v1/blob).
		if u, err := url.Parse(cfg.BlobBaseURL); err == nil && u.Host != "" {
			u.Path = strings.TrimRight(path.Dir(u.Path), "/") + "/promotion-images/"
			s.imgBase = u.String()
		}
	}
	return s, nil
}

// SetImages dan SetClock dipakai uji.
func (s *Service) SetImages(st imageStore, base string) { s.store, s.imgBase = st, base }
func (s *Service) SetClock(now func() time.Time)        { s.now = now }

func (s *Service) Mount(r chi.Router) {
	w := httpx.Wrap
	r.Group(func(r chi.Router) {
		r.Use(s.mem.Authenticate)
		r.Get("/membership/promotions", w(s.handleMemberList))
		r.Get("/membership/support", w(s.handleSupport))
	})
	r.Get("/promotion-images/{name}", w(s.handlePublicImage))
	// Halaman web publik "Hapus akun" (dokumen 49 HA-7): hanya nomor dan jam layanan member, tanpa login.
	r.With(httpx.NewRateLimiter(s.publicPerMin).Middleware).Get("/public/support", w(s.handleSupport))
	r.Group(func(r chi.Router) {
		r.Use(s.adm.Authenticate)
		view, edit := admin.Require("promotions:view"), admin.Require("promotions:edit")
		r.With(view).Get("/admin/promotions", w(s.handleList))
		r.With(edit).Post("/admin/promotions", w(s.handleCreate))
		r.With(view).Get("/admin/promotions/{promotion_id}", w(s.handleGet))
		r.With(edit).Patch("/admin/promotions/{promotion_id}", w(s.handleUpdate))
		r.With(view).Get("/admin/promotions/{promotion_id}/image", w(s.handleAdminImage))
		r.With(edit).Put("/admin/promotions/{promotion_id}/image", w(s.handleImagePut))
		r.With(edit).Delete("/admin/promotions/{promotion_id}/image", w(s.handleImageDelete))
	})
}

// ---------- model ----------

type item struct {
	ID        uuid.UUID  `json:"id"`
	Kind      string     `json:"kind"`
	Title     string     `json:"title"`
	Body      *string    `json:"body"`
	HasImage  bool       `json:"has_image"`
	StartAt   *time.Time `json:"start_at"`
	EndAt     *time.Time `json:"end_at"`
	SortOrder int        `json:"sort_order"`
	Status    string     `json:"status"`
	// Tayang: ACTIVE dan dalam periode (yang dilihat member saat ini).
	Live      bool      `json:"live"`
	UpdatedAt time.Time `json:"updated_at"`
	id        int64
	image     *string
}

const cols = `p.id, p.public_id, p.kind, p.title, p.body, p.image_object_key, p.start_at, p.end_at, p.sort_order,
	p.status, p.updated_at`

// liveCond: item tampil di aplikasi member ($1 = sekarang).
const liveCond = `p.status = 'ACTIVE' AND (p.start_at IS NULL OR p.start_at <= $1) AND (p.end_at IS NULL OR p.end_at > $1)`

func scan(row pgx.Row, now time.Time) (*item, error) {
	var x item
	if err := row.Scan(&x.id, &x.ID, &x.Kind, &x.Title, &x.Body, &x.image, &x.StartAt, &x.EndAt, &x.SortOrder,
		&x.Status, &x.UpdatedAt); err != nil {
		return nil, err
	}
	x.HasImage = x.image != nil
	x.Live = x.Status == "ACTIVE" && (x.StartAt == nil || !x.StartAt.After(now)) && (x.EndAt == nil || x.EndAt.After(now))
	return &x, nil
}

func (s *Service) one(ctx context.Context, q db.Q, r *http.Request, lock bool) (*item, error) {
	pub, err := uuid.Parse(chi.URLParam(r, "promotion_id"))
	if err != nil {
		return nil, httpx.ErrNotFound()
	}
	sql := `SELECT ` + cols + ` FROM promotions p WHERE p.public_id = $1`
	if lock {
		sql += ` FOR UPDATE`
	}
	x, err := scan(q.QueryRow(ctx, sql, pub), s.now())
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, httpx.ErrNotFound()
	}
	return x, err
}

// ---------- admin ----------

func (s *Service) handleList(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	q := r.URL.Query()
	f := httpx.Fields{}
	var kind, status *string
	if v := q.Get("kind"); v != "" {
		if !slices.Contains(kinds, v) {
			f.Add("kind", "INVALID")
		}
		kind = &v
	}
	if v := q.Get("status"); v != "" {
		if !slices.Contains(statuses, v) {
			f.Add("status", "INVALID")
		}
		status = &v
	}
	if err := f.Err(); err != nil {
		return err
	}
	rows, err := s.pool.Query(ctx, `SELECT `+cols+` FROM promotions p
		WHERE ($1::text IS NULL OR p.kind = $1) AND ($2::text IS NULL OR p.status = $2)
		ORDER BY p.kind, p.sort_order, p.id`, kind, status)
	if err != nil {
		return err
	}
	defer rows.Close()
	now := s.now()
	out := []*item{}
	for rows.Next() {
		x, err := scan(rows, now)
		if err != nil {
			return err
		}
		out = append(out, x)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

func (s *Service) handleGet(w http.ResponseWriter, r *http.Request) error {
	x, err := s.one(r.Context(), s.pool, r, false)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, x, nil)
	return nil
}

type input struct {
	Kind      string     `json:"kind"`
	Title     string     `json:"title"`
	Body      *string    `json:"body"`
	StartAt   *time.Time `json:"start_at"`
	EndAt     *time.Time `json:"end_at"`
	SortOrder *int       `json:"sort_order"`
	Status    string     `json:"status"`
}

// check memeriksa kolom yang bisa diubah; kind hanya diperiksa saat membuat.
func (in *input) check(create bool) error {
	f := httpx.Fields{}
	if create && !slices.Contains(kinds, in.Kind) {
		f.Add("kind", "INVALID")
	}
	in.Title = strings.TrimSpace(in.Title)
	if n := utf8.RuneCountInString(in.Title); n < 1 || n > 120 {
		f.Add("title", "LENGTH")
	}
	if in.Body != nil {
		b := strings.TrimSpace(*in.Body)
		switch {
		case b == "":
			in.Body = nil
		case utf8.RuneCountInString(b) > 2000:
			f.Add("body", "LENGTH")
		default:
			in.Body = &b
		}
	}
	if in.StartAt != nil && in.EndAt != nil && !in.EndAt.After(*in.StartAt) {
		f.Add("end_at", "BEFORE_START")
	}
	if in.SortOrder == nil {
		z := 0
		in.SortOrder = &z
	} else if *in.SortOrder < 0 || *in.SortOrder > 10000 {
		f.Add("sort_order", "OUT_OF_RANGE")
	}
	if in.Status == "" {
		in.Status = "DRAFT"
	}
	if !slices.Contains(statuses, in.Status) {
		f.Add("status", "INVALID")
	}
	return f.Err()
}

func snapshot(x *item) map[string]any {
	return map[string]any{"kind": x.Kind, "title": x.Title, "body": x.Body, "start_at": x.StartAt, "end_at": x.EndAt,
		"sort_order": x.SortOrder, "status": x.Status, "image": x.HasImage}
}

func (s *Service) handleCreate(w http.ResponseWriter, r *http.Request) error {
	var in input
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := in.check(true); err != nil {
		return err
	}
	if in.Kind == "BANNER" && in.Status == "ACTIVE" {
		return httpx.Fields{"status": "IMAGE_REQUIRED"}.Err() // banner baru belum bergambar
	}
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	var out *item
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		out, err = scan(tx.QueryRow(ctx, `INSERT INTO promotions AS p (public_id, kind, title, body, start_at, end_at,
			sort_order, status, created_by_admin_id) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING `+cols,
			uuid.New(), in.Kind, in.Title, in.Body, in.StartAt, in.EndAt, *in.SortOrder, in.Status, p.AdminID), s.now())
		if err != nil {
			return err
		}
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID, Action: "promotion.create",
			EntityType: entity, EntityID: out.ID.String(), After: snapshot(out)})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 201, out, nil)
	return nil
}

// handleUpdate: PATCH dengan semua kolom yang bisa diubah (jenis tidak bisa diubah).
func (s *Service) handleUpdate(w http.ResponseWriter, r *http.Request) error {
	var in input
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.Kind != "" {
		return httpx.Fields{"kind": "NOT_ALLOWED"}.Err()
	}
	if err := in.check(false); err != nil {
		return err
	}
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	var out *item
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		cur, err := s.one(ctx, tx, r, true)
		if err != nil {
			return err
		}
		if cur.Kind == "BANNER" && in.Status == "ACTIVE" && !cur.HasImage {
			return httpx.Fields{"status": "IMAGE_REQUIRED"}.Err()
		}
		out, err = scan(tx.QueryRow(ctx, `UPDATE promotions AS p SET title = $2, body = $3, start_at = $4, end_at = $5,
			sort_order = $6, status = $7, updated_at = now() WHERE p.id = $1 RETURNING `+cols,
			cur.id, in.Title, in.Body, in.StartAt, in.EndAt, *in.SortOrder, in.Status), s.now())
		if err != nil {
			return err
		}
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID, Action: "promotion.update",
			EntityType: entity, EntityID: out.ID.String(), Before: snapshot(cur), After: snapshot(out)})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// ---------- gambar ----------

func (s *Service) dropImage(ctx context.Context, key *string) {
	if key == nil || s.store == nil {
		return
	}
	if err := s.store.Delete(*key); err != nil {
		slog.ErrorContext(ctx, "hapus gambar promosi", "key", *key, "err", err)
	}
}

func (s *Service) handleImagePut(w http.ResponseWriter, r *http.Request) error {
	if s.store == nil {
		return httpx.E(503, "INTERNAL_ERROR", "penyimpanan gambar belum diatur")
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxImageBytes+1))
	if err != nil {
		return err
	}
	ct := http.DetectContentType(body)
	switch {
	case len(body) == 0:
		return httpx.Fields{"body": "REQUIRED"}.Err()
	case len(body) > maxImageBytes:
		return httpx.E(422, "VALIDATION_FAILED", "input tidak valid").
			With("fields", map[string]string{"body": "TOO_LARGE"}).With("max_bytes", maxImageBytes)
	case !slices.Contains(imageTypes, ct): // jenis dari isi berkas, bukan dari header
		return httpx.Fields{"body": "NOT_AN_IMAGE"}.Err()
	}
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	key := imagePrefix + hex.EncodeToString(b)
	if err := s.store.Write(key, body); err != nil {
		return err
	}
	var out *item
	var old *string
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		cur, err := s.one(ctx, tx, r, true)
		if err != nil {
			return err
		}
		old = cur.image
		if out, err = scan(tx.QueryRow(ctx, `UPDATE promotions AS p SET image_object_key = $2, updated_at = now()
			WHERE p.id = $1 RETURNING `+cols, cur.id, key), s.now()); err != nil {
			return err
		}
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID, Action: "promotion.image_set",
			EntityType: entity, EntityID: out.ID.String(), Before: map[string]any{"image": old != nil},
			After: map[string]any{"image": true, "size_bytes": len(body), "content_type": ct}})
	})
	if err != nil {
		s.dropImage(ctx, &key)
		return err
	}
	s.dropImage(ctx, old)
	httpx.Data(w, 200, out, nil)
	return nil
}

func (s *Service) handleImageDelete(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	var out *item
	var old *string
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		cur, err := s.one(ctx, tx, r, true)
		if err != nil {
			return err
		}
		out = cur
		if cur.image == nil {
			return nil
		}
		if cur.Kind == "BANNER" && cur.Status == "ACTIVE" {
			return httpx.E(409, "STATE_CONFLICT", "banner aktif wajib bergambar").With("reason", "ACTIVE_BANNER")
		}
		old = cur.image
		if out, err = scan(tx.QueryRow(ctx, `UPDATE promotions AS p SET image_object_key = NULL, updated_at = now()
			WHERE p.id = $1 RETURNING `+cols, cur.id), s.now()); err != nil {
			return err
		}
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID, Action: "promotion.image_delete",
			EntityType: entity, EntityID: out.ID.String(), Before: map[string]any{"image": true},
			After: map[string]any{"image": false}})
	})
	if err != nil {
		return err
	}
	s.dropImage(ctx, old)
	httpx.Data(w, 200, out, nil)
	return nil
}

// serveImage mengirim berkas; jenisnya dibaca dari isi berkas.
func (s *Service) serveImage(w http.ResponseWriter, key string, cache string) error {
	if s.store == nil {
		return httpx.ErrNotFound()
	}
	f, err := s.store.Open(key)
	if err != nil {
		return httpx.ErrNotFound()
	}
	defer f.Close()
	head := make([]byte, 512)
	n, _ := io.ReadFull(f, head)
	ct := http.DetectContentType(head[:n])
	if !slices.Contains(imageTypes, ct) {
		return httpx.ErrNotFound()
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	h := w.Header()
	h.Set("Content-Type", ct)
	h.Set("Cache-Control", cache)
	h.Set("Content-Disposition", "inline")
	h.Set("X-Content-Type-Options", "nosniff")
	if strings.HasPrefix(cache, "public") {
		h.Set("Access-Control-Allow-Origin", "*") // gambar promosi bukan data pribadi
		h.Set("Cross-Origin-Resource-Policy", "cross-origin")
	}
	w.WriteHeader(200)
	_, _ = io.Copy(w, f)
	return nil
}

func (s *Service) handleAdminImage(w http.ResponseWriter, r *http.Request) error {
	x, err := s.one(r.Context(), s.pool, r, false)
	if err != nil {
		return err
	}
	if x.image == nil {
		return httpx.ErrNotFound()
	}
	return s.serveImage(w, *x.image, "private, no-store")
}

// handlePublicImage: tanpa autentikasi, hanya untuk item ACTIVE. Nama berubah setiap gambar diganti.
func (s *Service) handlePublicImage(w http.ResponseWriter, r *http.Request) error {
	name := chi.URLParam(r, "name")
	if !imageName.MatchString(name) {
		return httpx.ErrNotFound()
	}
	var ok bool
	if err := s.pool.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM promotions WHERE image_object_key = $1
		AND status = 'ACTIVE')`, imagePrefix+name).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return httpx.ErrNotFound()
	}
	return s.serveImage(w, imagePrefix+name, "public, max-age=86400")
}

func (s *Service) imageURL(key *string) *string {
	if key == nil || s.imgBase == "" {
		return nil
	}
	u := s.imgBase + strings.TrimPrefix(*key, imagePrefix)
	return &u
}

// ---------- member ----------

type memberItem struct {
	ID       uuid.UUID  `json:"id"`
	Kind     string     `json:"kind"`
	Title    string     `json:"title"`
	Body     *string    `json:"body"`
	ImageURL *string    `json:"image_url"`
	StartAt  *time.Time `json:"start_at"`
	EndAt    *time.Time `json:"end_at"`
}

func (s *Service) handleMemberList(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	now := s.now()
	rows, err := s.pool.Query(ctx, `SELECT `+cols+` FROM promotions p WHERE `+liveCond+`
		ORDER BY p.kind, p.sort_order, p.id`, now)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []memberItem{}
	for rows.Next() {
		x, err := scan(rows, now)
		if err != nil {
			return err
		}
		out = append(out, memberItem{ID: x.ID, Kind: x.Kind, Title: x.Title, Body: x.Body, ImageURL: s.imageURL(x.image),
			StartAt: x.StartAt, EndAt: x.EndAt})
	}
	if err := rows.Err(); err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// handleSupport: kontak layanan member dari Konfigurasi sistem (support.cs_phone, support.cs_hours); null bila kosong.
func (s *Service) handleSupport(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.pool.Query(r.Context(), `SELECT key, value FROM system_settings
		WHERE key IN ('support.cs_phone', 'support.cs_hours')`)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := struct {
		CSPhone *string `json:"cs_phone"`
		CSHours *string `json:"cs_hours"`
	}{}
	for rows.Next() {
		var k string
		var raw json.RawMessage
		if err := rows.Scan(&k, &raw); err != nil {
			return err
		}
		var v string
		if json.Unmarshal(raw, &v) != nil || v == "" {
			continue
		}
		if k == "support.cs_phone" {
			out.CSPhone = &v
		} else {
			out.CSHours = &v
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}
