package leaderboard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/members"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

const pageSizeMax = 100

type Service struct {
	pool *pgxpool.Pool
	adm  *admin.Service
	mem  *members.Service
	now  func() time.Time
}

func New(pool *pgxpool.Pool, adm *admin.Service, mem *members.Service) *Service {
	return &Service{pool: pool, adm: adm, mem: mem, now: time.Now}
}

type Entry struct {
	Rank     int       `json:"rank"`
	MemberID uuid.UUID `json:"member_id"`
	Name     string    `json:"name"`
	Points   int64     `json:"points"`
}

type Review struct {
	Year       int       `json:"year"`
	Winners    []Entry   `json:"winners"`
	Note       string    `json:"note"`
	Reviewer   string    `json:"reviewer"`
	ReviewedAt time.Time `json:"reviewed_at"`
}

type reviewInput struct {
	WinnerIDs []uuid.UUID `json:"winner_ids"`
	Note      string      `json:"note"`
}

func (s *Service) Mount(r chi.Router) {
	w := httpx.Wrap
	r.Group(func(r chi.Router) {
		r.Use(s.mem.Authenticate)
		r.Get("/membership/leaderboard", w(s.handleMember))
	})
	r.Group(func(r chi.Router) {
		r.Use(s.adm.Authenticate)
		r.With(admin.Require("leaderboard:view")).Get("/admin/leaderboards/{year}", w(s.handleAdminGet))
		r.With(admin.Require("leaderboard:review")).Post("/admin/leaderboards/{year}", w(s.handleReview))
	})
}

func yearRange(year int) (time.Time, time.Time) {
	start := time.Date(year, time.January, 1, 0, 0, 0, 0, time.Local)
	return start, start.AddDate(1, 0, 0)
}

func parseYear(r *http.Request, now time.Time, allowCurrent bool) (int, error) {
	raw := chi.URLParam(r, "year")
	if raw == "" {
		raw = r.URL.Query().Get("year")
	}
	if raw == "" && allowCurrent {
		return now.In(time.Local).Year(), nil
	}
	year, err := strconv.Atoi(raw)
	if err != nil || year < 2000 || year > 9998 {
		return 0, httpx.Fields{"year": "INVALID"}.Err()
	}
	if year > now.In(time.Local).Year() {
		return 0, httpx.Fields{"year": "FUTURE"}.Err()
	}
	return year, nil
}

func pagination(r *http.Request) (int, int, error) {
	page, err := httpx.IntQuery(r, "page", 1, 1, 1_000_000)
	if err != nil {
		return 0, 0, err
	}
	size, err := httpx.IntQuery(r, "page_size", 50, 1, pageSizeMax)
	if err != nil {
		return 0, 0, err
	}
	return page, size, nil
}

const rankedSQL = `
WITH score AS (
	SELECT membership_id, GREATEST(COALESCE(sum(points), 0), 0)::bigint AS points
	FROM point_ledger
	WHERE created_at >= $1 AND created_at < $2
	  AND source_type IN ('ACCRUAL', 'BONUS')
	  AND entry_type IN ('EARNING', 'BONUS', 'ADJUSTMENT', 'REVERSAL')
	GROUP BY membership_id
), ranked AS (
	SELECT rank() OVER (ORDER BY COALESCE(s.points, 0) DESC)::integer AS rank,
	       u.public_id AS member_id, u.name, COALESCE(s.points, 0)::bigint AS points,
	       ms.joined_at, ms.id AS membership_id
	FROM memberships ms
	JOIN member_users u ON u.id = ms.member_user_id
	LEFT JOIN score s ON s.membership_id = ms.id
	WHERE u.deactivated_at IS NULL AND u.anonymized_at IS NULL
) `

// loadPage: scoredOnly menyaring member tanpa poin pada tahun itu (daftar di aplikasi member, dokumen 49 AU-11);
// peringkat tetap dihitung dari semua member, dan posisi member sendiri tetap tampil lewat loadMe.
func loadPage(ctx context.Context, q db.Q, year, page, size int, scoredOnly bool) ([]Entry, int, error) {
	start, end := yearRange(year)
	where := ""
	if scoredOnly {
		where = ` WHERE points > 0`
	}
	var total int
	if err := q.QueryRow(ctx, rankedSQL+`SELECT count(*) FROM ranked`+where, start, end).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := q.Query(ctx, rankedSQL+`SELECT rank, member_id, name, points FROM ranked`+where+`
		ORDER BY points DESC, joined_at, membership_id LIMIT $3 OFFSET $4`,
		start, end, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	entries, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Entry, error) {
		var e Entry
		err := row.Scan(&e.Rank, &e.MemberID, &e.Name, &e.Points)
		return e, err
	})
	return entries, total, err
}

func loadMe(ctx context.Context, q db.Q, year int, membershipID int64) (*Entry, error) {
	start, end := yearRange(year)
	var e Entry
	err := q.QueryRow(ctx, rankedSQL+`SELECT rank, member_id, name, points FROM ranked WHERE membership_id = $3`,
		start, end, membershipID).Scan(&e.Rank, &e.MemberID, &e.Name, &e.Points)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &e, err
}

func loadCandidates(ctx context.Context, q db.Q, year int) ([]Entry, error) {
	start, end := yearRange(year)
	rows, err := q.Query(ctx, rankedSQL+`SELECT rank, member_id, name, points FROM ranked
		WHERE rank <= 5 AND points > 0 ORDER BY points DESC, joined_at, membership_id`, start, end)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Entry, error) {
		var e Entry
		err := row.Scan(&e.Rank, &e.MemberID, &e.Name, &e.Points)
		return e, err
	})
}

func (s *Service) handleMember(w http.ResponseWriter, r *http.Request) error {
	year, err := parseYear(r, s.now(), true)
	if err != nil {
		return err
	}
	page, size, err := pagination(r)
	if err != nil {
		return err
	}
	m := members.MemberFrom(r.Context())
	entries, total, err := loadPage(r.Context(), s.pool, year, page, size, true)
	if err != nil {
		return err
	}
	me, err := loadMe(r.Context(), s.pool, year, m.MembershipID)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, map[string]any{
		"year": year, "rankings": entries, "me": me,
	}, httpx.PageMeta{Page: page, PageSize: size, Total: total})
	return nil
}

type adminResponse struct {
	Year             int     `json:"year"`
	Rankings         []Entry `json:"rankings"`
	WinnerCandidates []Entry `json:"winner_candidates"`
	Review           *Review `json:"review"`
}

func (s *Service) handleAdminGet(w http.ResponseWriter, r *http.Request) error {
	p := admin.PrincipalFrom(r.Context())
	if !p.AllDatabases {
		return httpx.ErrForbidden("peringkat global hanya dapat dilihat admin dengan cakupan semua perusahaan")
	}
	year, err := parseYear(r, s.now(), false)
	if err != nil {
		return err
	}
	page, size, err := pagination(r)
	if err != nil {
		return err
	}
	entries, total, err := loadPage(r.Context(), s.pool, year, page, size, false)
	if err != nil {
		return err
	}
	candidates, err := loadCandidates(r.Context(), s.pool, year)
	if err != nil {
		return err
	}
	review, err := s.loadReview(r.Context(), s.pool, year)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, adminResponse{Year: year, Rankings: entries, WinnerCandidates: candidates, Review: review},
		httpx.PageMeta{Page: page, PageSize: size, Total: total})
	return nil
}

func (s *Service) loadReview(ctx context.Context, q db.Q, year int) (*Review, error) {
	var out Review
	var raw []byte
	err := q.QueryRow(ctx, `SELECT r.year, r.winners, r.note, a.name, r.reviewed_at
		FROM leaderboard_year_reviews r JOIN admin_users a ON a.id = r.reviewed_by_admin_id WHERE r.year = $1`, year).
		Scan(&out.Year, &raw, &out.Note, &out.Reviewer, &out.ReviewedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &out.Winners); err != nil {
		return nil, fmt.Errorf("decode leaderboard winners: %w", err)
	}
	out.ReviewedAt = out.ReviewedAt.UTC()
	return &out, nil
}

func (s *Service) handleReview(w http.ResponseWriter, r *http.Request) error {
	p := admin.PrincipalFrom(r.Context())
	if !p.AllDatabases {
		return httpx.ErrForbidden("konfirmasi pemenang global memerlukan cakupan semua perusahaan")
	}
	year, err := parseYear(r, s.now(), false)
	if err != nil {
		return err
	}
	if year >= s.now().In(time.Local).Year() {
		return httpx.E(409, "STATE_CONFLICT", "tahun leaderboard belum berakhir")
	}
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if !admin.ValidIdempotencyKey(key) {
		return httpx.Fields{"Idempotency-Key": "INVALID"}.Err()
	}
	var in reviewInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	in.Note = strings.TrimSpace(in.Note)
	if len(in.WinnerIDs) != 5 {
		return httpx.Fields{"winner_ids": "MUST_SELECT_FIVE"}.Err()
	}
	if n := utf8.RuneCountInString(in.Note); n < 5 || n > 500 {
		return httpx.Fields{"note": "INVALID_LENGTH"}.Err()
	}
	selected := make(map[uuid.UUID]bool, len(in.WinnerIDs))
	for _, id := range in.WinnerIDs {
		if selected[id] {
			return httpx.Fields{"winner_ids": "DUPLICATE"}.Err()
		}
		selected[id] = true
	}

	var result *Review
	err = db.InTx(r.Context(), s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtext('leaderboard-key'), hashtext($1))`, key); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtext('leaderboard-year'), $1)`, year); err != nil {
			return err
		}
		var existingYear int
		err := tx.QueryRow(r.Context(), `SELECT year FROM leaderboard_year_reviews WHERE idempotency_key = $1`, key).Scan(&existingYear)
		if err == nil {
			if existingYear != year {
				return httpx.E(409, "IDEMPOTENCY_KEY_REUSED", "Idempotency-Key sudah dipakai untuk permintaan lain")
			}
			result, err = s.loadReview(r.Context(), tx, year)
			if err != nil {
				return err
			}
			if result == nil {
				return fmt.Errorf("leaderboard review missing for idempotency key")
			}
			sameWinners := len(result.Winners) == len(selected)
			for _, winner := range result.Winners {
				if !selected[winner.MemberID] {
					sameWinners = false
					break
				}
			}
			if !sameWinners || result.Note != in.Note {
				return httpx.E(409, "IDEMPOTENCY_KEY_REUSED", "Idempotency-Key sudah dipakai untuk permintaan lain")
			}
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		existing, err := s.loadReview(r.Context(), tx, year)
		if err != nil {
			return err
		}
		if existing != nil {
			return httpx.E(409, "STATE_CONFLICT", "pemenang tahun ini sudah dikonfirmasi")
		}
		candidates, err := loadCandidates(r.Context(), tx, year)
		if err != nil {
			return err
		}
		if len(candidates) < 5 {
			return httpx.E(409, "STATE_CONFLICT", "belum ada lima member dengan poin positif untuk dipilih")
		}
		winners := make([]Entry, 0, 5)
		for _, candidate := range candidates {
			if selected[candidate.MemberID] {
				winners = append(winners, candidate)
			}
		}
		if len(winners) != 5 {
			return httpx.Fields{"winner_ids": "NOT_TOP_CANDIDATES"}.Err()
		}
		sort.Slice(winners, func(i, j int) bool {
			if winners[i].Rank != winners[j].Rank {
				return winners[i].Rank < winners[j].Rank
			}
			if winners[i].Points != winners[j].Points {
				return winners[i].Points > winners[j].Points
			}
			return winners[i].Name < winners[j].Name
		})
		raw, err := json.Marshal(winners)
		if err != nil {
			return err
		}
		now := s.now().UTC()
		_, err = tx.Exec(r.Context(), `INSERT INTO leaderboard_year_reviews
			(year, winners, note, idempotency_key, reviewed_by_admin_id, reviewed_at)
			VALUES ($1, $2::jsonb, $3, $4, $5, $6)`, year, raw, in.Note, key, p.AdminID, now)
		if err != nil {
			return err
		}
		if err := admin.Audit(r.Context(), tx, admin.AuditEntry{
			ActorType: "ADMIN", ActorID: &p.AdminID, Action: "leaderboard.review",
			EntityType: "leaderboard_year", EntityID: strconv.Itoa(year),
			After: map[string]any{"winners": winners, "note": in.Note},
		}); err != nil {
			return err
		}
		result, err = s.loadReview(r.Context(), tx, year)
		return err
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 201, result, nil)
	return nil
}
