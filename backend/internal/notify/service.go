// Package notify: kotak notifikasi member (M-21), pengaturan pemberitahuan (M-25, RN-1/RN-2), job outbox.dispatch
// yang mengubah event menjadi notifikasi dan push, serta pengingat poin kedaluwarsa (I-6a, dokumen 41 §2).
// Kotak notifikasi selalu menyimpan semua kabar; pengaturan hanya mematikan push.
package notify

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"egafood-membership/backend/internal/members"
	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/platform/opaque"
)

type Service struct {
	pool    *pgxpool.Pool
	mem     *members.Service
	push    Pusher
	cursors *opaque.Codec
	now     func() time.Time
}

func New(pool *pgxpool.Pool, mem *members.Service, cfg *config.Config) (*Service, error) {
	c, err := opaque.New(cfg.DataEncryptionKey, "member-notifications-cursor")
	if err != nil {
		return nil, err
	}
	p, err := NewPusher(cfg)
	if err != nil {
		return nil, err
	}
	return &Service{pool: pool, mem: mem, push: p, cursors: c, now: time.Now}, nil
}

// SetClock dan SetPusher untuk uji.
func (s *Service) SetClock(now func() time.Time) { s.now = now }
func (s *Service) SetPusher(p Pusher)            { s.push = p }

func (s *Service) Mount(r chi.Router) {
	w := httpx.Wrap
	r.Group(func(r chi.Router) {
		r.Use(s.mem.Authenticate)
		r.Get("/notifications", w(s.handleList))
		r.Post("/notifications/read-all", w(s.handleReadAll))
		r.Post("/notifications/{notification_id}/read", w(s.handleRead))
		r.Get("/notifications/preferences", w(s.handleGetPrefs))
		r.Put("/notifications/preferences", w(s.handlePutPrefs))
	})
}

type target struct {
	Screen string  `json:"screen"`
	ID     *string `json:"id"`
}

type notification struct {
	ID        uuid.UUID `json:"id"`
	Category  string    `json:"category"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Target    *target   `json:"target"`
	CreatedAt time.Time `json:"created_at"`
	Read      bool      `json:"read"`
}

func (s *Service) handleList(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	limit, err := httpx.IntQuery(r, "limit", 20, 1, 100)
	if err != nil {
		return err
	}
	off := 0
	if c := r.URL.Query().Get("cursor"); c != "" {
		v, err := s.cursors.Decode(c)
		if err != nil || v < 0 {
			return httpx.Fields{"cursor": "INVALID"}.Err()
		}
		off = int(v)
	}
	rows, err := s.pool.Query(ctx, `SELECT public_id, type, title, body, category, data->'target'->>'screen',
		  data->'target'->>'id', created_at, read_at IS NOT NULL
		FROM notifications WHERE member_user_id = $1 ORDER BY created_at DESC, id DESC OFFSET $2 LIMIT $3`,
		m.UserID, off, limit+1)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (notification, error) {
		var n notification
		var screen, id *string
		if err := r.Scan(&n.ID, &n.Type, &n.Title, &n.Body, &n.Category, &screen, &id, &n.CreatedAt, &n.Read); err != nil {
			return n, err
		}
		if screen != nil {
			n.Target = &target{Screen: *screen, ID: id}
		}
		return n, nil
	})
	if err != nil {
		return err
	}
	if list == nil {
		list = []notification{}
	}
	more := len(list) > limit
	if more {
		list = list[:limit]
	}
	var next *string
	if more {
		c := s.cursors.Encode(int64(off + limit))
		next = &c
	}
	var unread int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE member_user_id = $1 AND read_at IS NULL`,
		m.UserID).Scan(&unread); err != nil {
		return err
	}
	httpx.Data(w, 200, list, map[string]any{"next_cursor": next, "unread_count": unread})
	return nil
}

func (s *Service) handleRead(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	id, err := uuid.Parse(chi.URLParam(r, "notification_id"))
	if err != nil {
		return httpx.ErrNotFound()
	}
	var found bool
	if err := s.pool.QueryRow(ctx, `WITH u AS (UPDATE notifications SET read_at = COALESCE(read_at, $3)
		  WHERE public_id = $1 AND member_user_id = $2 RETURNING 1)
		SELECT EXISTS (SELECT 1 FROM u)`, id, m.UserID, s.now()).Scan(&found); err != nil {
		return err
	}
	if !found {
		return httpx.ErrNotFound()
	}
	httpx.NoContent(w)
	return nil
}

func (s *Service) handleReadAll(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	if _, err := s.pool.Exec(ctx, `UPDATE notifications SET read_at = $2 WHERE member_user_id = $1 AND read_at IS NULL`,
		m.UserID, s.now()); err != nil {
		return err
	}
	httpx.NoContent(w)
	return nil
}

type prefs struct {
	PointsTransactions bool `json:"points_transactions"`
	Redemption         bool `json:"redemption"`
	ProgramInfo        bool `json:"program_info"`
}

// defaultPrefs: bila baris belum ada (member lama). Promo mati sampai member menyalakan (RN-2).
var defaultPrefs = prefs{PointsTransactions: true, Redemption: true, ProgramInfo: false}

func loadPrefs(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, userID int64) (prefs, error) {
	p := prefs{}
	err := q.QueryRow(ctx, `SELECT points_transactions, redemption, program_info FROM member_notification_preferences
		WHERE member_user_id = $1`, userID).Scan(&p.PointsTransactions, &p.Redemption, &p.ProgramInfo)
	if errors.Is(err, pgx.ErrNoRows) {
		return defaultPrefs, nil
	}
	return p, err
}

func (p prefs) allows(category string) bool {
	switch category {
	case CategoryPoints:
		return p.PointsTransactions
	case CategoryRedemption:
		return p.Redemption
	case CategoryProgram:
		return p.ProgramInfo
	}
	return false
}

func (s *Service) handleGetPrefs(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := loadPrefs(ctx, s.pool, members.MemberFrom(ctx).UserID)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, p, nil)
	return nil
}

func (s *Service) handlePutPrefs(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var in struct {
		PointsTransactions *bool `json:"points_transactions"`
		Redemption         *bool `json:"redemption"`
		ProgramInfo        *bool `json:"program_info"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	f := httpx.Fields{}
	if in.PointsTransactions == nil {
		f.Add("points_transactions", "REQUIRED")
	}
	if in.Redemption == nil {
		f.Add("redemption", "REQUIRED")
	}
	if in.ProgramInfo == nil {
		f.Add("program_info", "REQUIRED")
	}
	if err := f.Err(); err != nil {
		return err
	}
	p := prefs{PointsTransactions: *in.PointsTransactions, Redemption: *in.Redemption, ProgramInfo: *in.ProgramInfo}
	if _, err := s.pool.Exec(ctx, `INSERT INTO member_notification_preferences (member_user_id, points_transactions,
		  redemption, program_info) VALUES ($1, $2, $3, $4)
		ON CONFLICT (member_user_id) DO UPDATE SET points_transactions = EXCLUDED.points_transactions,
		  redemption = EXCLUDED.redemption, program_info = EXCLUDED.program_info`,
		members.MemberFrom(ctx).UserID, p.PointsTransactions, p.Redemption, p.ProgramInfo); err != nil {
		return err
	}
	httpx.Data(w, 200, p, nil)
	return nil
}
