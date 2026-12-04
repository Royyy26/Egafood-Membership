// Package adminview: layar baca admin yang melengkapi menu (dokumen 46): Daftar dan detail member (A-07, A-09),
// Ledger poin (A-17), Adjustment & bonus (A-18, memakai ledger), Validasi poin (A-16), Konflik & duplikat (A-10),
// Customer Accurate (A-11), dan Riwayat mapping (A-12). Semua endpoint hanya membaca; aksi yang mengubah data
// menunggu keputusan bisnis. Data scope admin (G-28) diterapkan di setiap query.
package adminview

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/membercat"
	"egafood-membership/backend/internal/members"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

type Service struct {
	pool *pgxpool.Pool
	adm  *admin.Service
}

func New(pool *pgxpool.Pool, adm *admin.Service) *Service { return &Service{pool: pool, adm: adm} }

func (s *Service) Mount(r chi.Router) {
	w := httpx.Wrap
	r.Group(func(r chi.Router) {
		r.Use(s.adm.Authenticate)
		r.With(admin.Require("members:view")).Get("/admin/members", w(s.handleMembers))
		r.With(admin.Require("members:view")).Get("/admin/members/{member_id}", w(s.handleMember))
		r.With(admin.Require("members:edit")).Post("/admin/members/{member_id}/category", w(s.handleSetCategory))
		r.With(admin.Require("members:edit")).Post("/admin/members/{member_id}/notes", w(s.handleAddNote))
		r.With(admin.Require("members:view")).Get("/admin/member-summary", w(s.handleMemberSummary))
		// Nama kategori dipakai layar member, mapping, aturan poin, reward, laporan, dan Overview (dokumen 51 KM-4).
		r.With(admin.RequireAny(categoryReaders...)).Get("/admin/member-categories", w(s.handleCategories))
		r.With(admin.Require("member_categories:manage")).Post("/admin/member-categories", w(s.handleCreateCategory))
		r.With(admin.Require("member_categories:manage")).Patch("/admin/member-categories/{code}", w(s.handleUpdateCategory))
		r.With(admin.Require("member_categories:manage")).Delete("/admin/member-categories/{code}", w(s.handleDeleteCategory))
		r.With(admin.Require("point_ledger:view")).Get("/admin/point-ledger", w(s.handleLedger))
		r.With(admin.Require("points.activation:approve")).Get("/admin/points/awaiting-validation", w(s.handleAwaiting))
		r.With(admin.Require("mappings:view")).Get("/admin/mapping-history", w(s.handleMappingHistory))
		r.With(admin.Require("mappings:view")).Get("/admin/mapping-duplicates", w(s.handleDuplicates))
		r.With(admin.Require("mappings:view")).Get("/admin/accurate-customers/browse", w(s.handleCustomerBrowse))
	})
}

// ---------- bantuan ----------

type memberRef struct {
	ID     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Number *string   `json:"membership_number"`
}

func ptr[T any](v T) *T { return &v }

// scopeIDs: nil = semua database; selain itu daftar ID (bisa kosong) untuk `= ANY`.
func scopeIDs(ctx context.Context) []int64 { return admin.PrincipalFrom(ctx).ScopeIDs() }

// dbFilter membaca database_id (UUID publik) opsional; di luar data scope atau tidak dikenal → 404.
func (s *Service) dbFilter(ctx context.Context, r *http.Request, required bool) (*int64, *admin.CompanyRef, error) {
	v := strings.TrimSpace(r.URL.Query().Get("database_id"))
	if v == "" {
		if required {
			return nil, nil, httpx.Fields{"database_id": "REQUIRED"}.Err()
		}
		return nil, nil, nil
	}
	pub, err := uuid.Parse(v)
	if err != nil {
		return nil, nil, httpx.Fields{"database_id": "INVALID"}.Err()
	}
	var id int64
	var name string
	err = s.pool.QueryRow(ctx, `SELECT id, alias FROM accurate_databases WHERE public_id = $1`, pub).Scan(&id, &name)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !admin.PrincipalFrom(ctx).InScope(id)) {
		return nil, nil, httpx.ErrNotFound()
	}
	if err != nil {
		return nil, nil, err
	}
	return &id, &admin.CompanyRef{DatabaseID: pub, Name: name}, nil
}

func searchText(r *http.Request) (string, error) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len([]rune(q)) > 100 {
		return "", httpx.Fields{"q": "INVALID_LENGTH"}.Err()
	}
	return q, nil
}

func oneOf(r *http.Request, name string, allowed ...string) (*string, error) {
	v := strings.TrimSpace(r.URL.Query().Get(name))
	if v == "" {
		return nil, nil
	}
	for _, a := range allowed {
		if v == a {
			return &v, nil
		}
	}
	return nil, httpx.Fields{name: "INVALID"}.Err()
}

func dateQuery(r *http.Request, name string) (*time.Time, error) {
	v := strings.TrimSpace(r.URL.Query().Get(name))
	if v == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", v)
	if err != nil {
		return nil, httpx.Fields{name: "INVALID_DATE"}.Err()
	}
	return &t, nil
}

func companyOf(id *uuid.UUID, name *string) *admin.CompanyRef {
	if id == nil || name == nil {
		return nil
	}
	return &admin.CompanyRef{DatabaseID: *id, Name: *name}
}

func maskPtr(p *string) *string {
	if p == nil || *p == "" {
		return nil
	}
	return ptr(members.MaskPhone(*p))
}

// ---------- A-07 dan A-09: daftar member ----------

var accountStatuses = []string{"INVITED", "REGISTERED", "PENDING_VERIFICATION", "VERIFIED", "REJECTED", "SUSPENDED", "INACTIVE"}

type memberRow struct {
	ID            uuid.UUID  `json:"id"`
	Number        string     `json:"membership_number"`
	Name          string     `json:"name"`
	PhoneMasked   string     `json:"phone_masked"`
	Category      string     `json:"category"`
	Status        string     `json:"account_status"`
	CompanyName   *string    `json:"company_name"`
	JoinedAt      time.Time  `json:"joined_at"`
	VerifiedAt    *time.Time `json:"verified_at"`
	Available     int64      `json:"available_points"`
	Pending       int64      `json:"pending_points"`
	LinkedCount   int        `json:"linked_customers"`
	PendingClaims int        `json:"pending_mappings"`
	// V3-5: sumber kategori dan akun Accurate yang terhubung (dalam data scope).
	CategorySource string          `json:"category_source"`
	LinkedAccounts []linkedAccount `json:"linked_accounts"`
	FirstLinkedAt  *time.Time      `json:"first_linked_at"`
	NotesCount     int             `json:"notes_count"` // catatan internal admin (dokumen 49 P-2)
}

type linkedAccount struct {
	CustomerName string           `json:"customer_name"`
	Company      admin.CompanyRef `json:"company"`
}

// memberScope: admin dengan data scope hanya melihat member yang punya mapping di database dalam cakupannya.
const memberScope = `($1::bigint[] IS NULL OR EXISTS (SELECT 1 FROM membership_customer_mappings sm
	WHERE sm.membership_id = ms.id AND sm.accurate_database_id = ANY($1)))`

// memberSorts: urutan daftar member (dokumen 49 P-2). Kolom dari daftar tetap, bukan dari masukan pengguna.
var memberSorts = map[string]string{
	"joined_desc": `ms.joined_at DESC, ms.id DESC`,
	"joined_asc":  `ms.joined_at, ms.id`,
	"name":        `u.name, ms.id`,
	"category":    `(SELECT c.sort_order FROM member_categories c WHERE c.code = ms.category), u.name, ms.id`,
	"points_desc": `COALESCE((SELECT b.available FROM point_balances b WHERE b.membership_id = ms.id AND b.point_type = 'REWARD'), 0) DESC, ms.id DESC`,
}

var memberSortKeys = []string{"joined_desc", "joined_asc", "name", "category", "points_desc"}

func (s *Service) handleMembers(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	page, size, err := httpx.Page(r)
	if err != nil {
		return err
	}
	q, err := searchText(r)
	if err != nil {
		return err
	}
	status, err := oneOf(r, "status", accountStatuses...)
	if err != nil {
		return err
	}
	cats, err := membercat.AllCodes(ctx, s.pool)
	if err != nil {
		return err
	}
	category, err := oneOf(r, "category", cats...)
	if err != nil {
		return err
	}
	linked, err := oneOf(r, "linked", "true", "false")
	if err != nil {
		return err
	}
	sortKey, err := oneOf(r, "sort", memberSortKeys...)
	if err != nil {
		return err
	}
	order := memberSorts["joined_desc"]
	if sortKey != nil {
		order = memberSorts[*sortKey]
	}
	sc := scopeIDs(ctx)
	digits := strings.Map(func(c rune) rune {
		if c >= '0' && c <= '9' {
			return c
		}
		return -1
	}, q)
	where := ` FROM member_users u JOIN memberships ms ON ms.member_user_id = u.id
		WHERE u.anonymized_at IS NULL AND ` + memberScope + `
		  AND ($2 = '' OR u.name ILIKE '%' || $2 || '%' OR ms.membership_number ILIKE '%' || $2 || '%'
		       OR ms.company_name ILIKE '%' || $2 || '%' OR (length($3) >= 4 AND u.phone_e164 LIKE '%' || $3 || '%'))
		  AND ($4::text IS NULL OR ms.category = $4)`
	if linked != nil && *linked == "true" {
		where += ` AND EXISTS (SELECT 1 FROM membership_customer_mappings lm WHERE lm.membership_id = ms.id
		  AND lm.status = 'LINKED' AND ($1::bigint[] IS NULL OR lm.accurate_database_id = ANY($1)))`
	}
	args := []any{sc, q, digits, category}
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*)`+where+` AND ($5::text IS NULL OR u.account_status = $5)`,
		append(args, status)...).Scan(&total); err != nil {
		return err
	}
	// Jumlah per status untuk tab (tanpa saringan status).
	counts := map[string]int{}
	rows, err := s.pool.Query(ctx, `SELECT u.account_status, count(*)`+where+` GROUP BY 1`, args...)
	if err != nil {
		return err
	}
	for rows.Next() {
		var st string
		var n int
		if err := rows.Scan(&st, &n); err != nil {
			rows.Close()
			return err
		}
		counts[st] = n
	}
	rows.Close()
	rows, err = s.pool.Query(ctx, `SELECT u.public_id, ms.membership_number, u.name, u.phone_e164, ms.category,
		  u.account_status, ms.company_name, ms.joined_at, ms.verified_at,
		  COALESCE((SELECT b.available FROM point_balances b WHERE b.membership_id = ms.id AND b.point_type = 'REWARD'), 0),
		  COALESCE((SELECT b.pending FROM point_balances b WHERE b.membership_id = ms.id AND b.point_type = 'REWARD'), 0),
		  (SELECT count(*) FROM membership_customer_mappings m WHERE m.membership_id = ms.id AND m.status = 'LINKED'
		     AND ($1::bigint[] IS NULL OR m.accurate_database_id = ANY($1)))::int,
		  (SELECT count(*) FROM membership_customer_mappings m WHERE m.membership_id = ms.id
		     AND m.status IN ('PENDING_VERIFICATION','WAITING_MEMBER_DOCUMENT')
		     AND ($1::bigint[] IS NULL OR m.accurate_database_id = ANY($1)))::int,
		  ms.category_source,
		  (SELECT coalesce(jsonb_agg(jsonb_build_object('customer_name', c.name,
		       'company', jsonb_build_object('database_id', d.public_id, 'name', d.alias)) ORDER BY lm.linked_at, lm.id), '[]'::jsonb)
		     FROM membership_customer_mappings lm
		     JOIN accurate_customers c ON c.accurate_database_id = lm.accurate_database_id
		       AND c.accurate_customer_id = lm.accurate_customer_id
		     JOIN accurate_databases d ON d.id = lm.accurate_database_id
		     WHERE lm.membership_id = ms.id AND lm.status = 'LINKED'
		       AND ($1::bigint[] IS NULL OR lm.accurate_database_id = ANY($1))),
		  (SELECT min(lm.linked_at) FROM membership_customer_mappings lm WHERE lm.membership_id = ms.id
		     AND lm.status = 'LINKED' AND ($1::bigint[] IS NULL OR lm.accurate_database_id = ANY($1))),
		  (SELECT count(*) FROM member_notes n WHERE n.membership_id = ms.id)::int`+where+`
		  AND ($5::text IS NULL OR u.account_status = $5)
		ORDER BY `+order+` LIMIT $6 OFFSET $7`, append(args, status, size, (page-1)*size)...)
	if err != nil {
		return err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (memberRow, error) {
		var m memberRow
		var phone string
		err := r.Scan(&m.ID, &m.Number, &m.Name, &phone, &m.Category, &m.Status, &m.CompanyName, &m.JoinedAt,
			&m.VerifiedAt, &m.Available, &m.Pending, &m.LinkedCount, &m.PendingClaims, &m.CategorySource, &m.LinkedAccounts,
			&m.FirstLinkedAt, &m.NotesCount)
		m.PhoneMasked = members.MaskPhone(phone)
		return m, err
	})
	if err != nil {
		return err
	}
	if out == nil {
		out = []memberRow{}
	}
	httpx.Data(w, 200, out, map[string]any{"page": page, "page_size": size, "total": total, "status_counts": counts})
	return nil
}

// ---------- V3-4: kategori ditetapkan admin ----------

// handleSetCategory: admin menetapkan kategori member (dokumen 48 §8, Q4). Sumber menjadi ADMIN dan perubahan tercatat
// di audit log. Kategori baru berlaku untuk faktur yang dihitung sesudahnya; faktur yang sudah punya aturan tetap
// memakai aturan lamanya (snapshot aturan, §3.4 mesin poin). Member di luar data scope → 404.
func (s *Service) handleSetCategory(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	pub, err := uuid.Parse(chi.URLParam(r, "member_id"))
	if err != nil {
		return httpx.ErrNotFound()
	}
	var in struct {
		Category string `json:"category"`
		Reason   string `json:"reason"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	f := httpx.Fields{}
	// Hanya kategori aktif yang bisa dipilih (dokumen 51 KM-3).
	if ok, err := membercat.IsActive(ctx, s.pool, in.Category); err != nil {
		return err
	} else if !ok {
		f.Add("category", "INVALID")
	}
	reason := strings.TrimSpace(in.Reason)
	if n := utf8.RuneCountInString(reason); n < 3 || n > 500 {
		f.Add("reason", "LENGTH")
	}
	if err := f.Err(); err != nil {
		return err
	}
	aid := admin.PrincipalFrom(ctx).AdminID
	type result struct {
		ID       uuid.UUID `json:"id"`
		Category string    `json:"category"`
		Source   string    `json:"category_source"`
	}
	out := result{ID: pub}
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var msID int64
		var before, beforeSrc string
		err := tx.QueryRow(ctx, `SELECT ms.id, ms.category, ms.category_source
			FROM member_users u JOIN memberships ms ON ms.member_user_id = u.id
			WHERE u.public_id = $2 AND u.anonymized_at IS NULL AND `+memberScope+` FOR UPDATE OF ms`,
			scopeIDs(ctx), pub).Scan(&msID, &before, &beforeSrc)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.ErrNotFound()
		}
		if err != nil {
			return err
		}
		out.Category, out.Source = in.Category, "ADMIN"
		if before == in.Category && beforeSrc == "ADMIN" {
			return nil // tidak ada perubahan
		}
		if _, err := tx.Exec(ctx, `UPDATE memberships SET category = $2, category_source = 'ADMIN' WHERE id = $1`,
			msID, in.Category); err != nil {
			return err
		}
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &aid, Action: "member.category_change",
			EntityType: "member_user", EntityID: pub.String(),
			Before: map[string]any{"category": before, "category_source": beforeSrc},
			After:  map[string]any{"category": in.Category, "category_source": "ADMIN", "reason": reason}})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// ---------- P-2: catatan internal admin ----------

// handleAddNote: catatan baru (1–500 karakter). Catatan tidak bisa diubah atau dihapus (DP-3); koreksi = catatan baru.
// Member di luar data scope → 404. Isi catatan ikut di audit log.
func (s *Service) handleAddNote(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	pub, err := uuid.Parse(chi.URLParam(r, "member_id"))
	if err != nil {
		return httpx.ErrNotFound()
	}
	var in struct {
		Body string `json:"body"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	body := strings.TrimSpace(in.Body)
	switch n := utf8.RuneCountInString(body); {
	case n == 0:
		return httpx.Fields{"body": "REQUIRED"}.Err()
	case n > 500:
		return httpx.Fields{"body": "TOO_LONG"}.Err()
	}
	aid := admin.PrincipalFrom(ctx).AdminID
	var out memberNote
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var msID int64
		err := tx.QueryRow(ctx, `SELECT ms.id FROM member_users u JOIN memberships ms ON ms.member_user_id = u.id
			WHERE u.public_id = $2 AND u.anonymized_at IS NULL AND `+memberScope, scopeIDs(ctx), pub).Scan(&msID)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.ErrNotFound()
		}
		if err != nil {
			return err
		}
		var id int64
		if err := tx.QueryRow(ctx, `INSERT INTO member_notes (public_id, membership_id, body, created_by_admin_id)
			VALUES ($1, $2, $3, $4) RETURNING id`, uuid.New(), msID, body, aid).Scan(&id); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT `+noteCols+` WHERE n.id = $1`, id)
		if err != nil {
			return err
		}
		if out, err = pgx.CollectExactlyOneRow(rows, scanNote); err != nil {
			return err
		}
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &aid, Action: "member.note_add",
			EntityType: "member_user", EntityID: pub.String(), After: map[string]any{"note_id": out.ID, "body": body}})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 201, out, nil)
	return nil
}

// ---------- A-07: detail member ----------

type mappingItem struct {
	ID          uuid.UUID        `json:"id"`
	Status      string           `json:"status"`
	Method      string           `json:"match_method"`
	Company     admin.CompanyRef `json:"company"`
	CustomerNo  *string          `json:"customer_no"`
	SubmittedAt time.Time        `json:"submitted_at"`
	LinkedAt    *time.Time       `json:"linked_at"`
	UnlinkedAt  *time.Time       `json:"unlinked_at"`
}

type memberDetail struct {
	ID             uuid.UUID       `json:"id"`
	Number         string          `json:"membership_number"`
	Name           string          `json:"name"`
	PhoneMasked    string          `json:"phone_masked"`
	Email          *string         `json:"email"`
	Status         string          `json:"account_status"`
	Category       string          `json:"category"`
	CategorySource string          `json:"category_source"`
	CompanyName    *string         `json:"company_name"`
	PICName        *string         `json:"pic_name"`
	Address        *string         `json:"address"`
	Area           *string         `json:"distribution_area"`
	JoinedAt       time.Time       `json:"joined_at"`
	VerifiedAt     *time.Time      `json:"verified_at"`
	VerifiedBy     *admin.AdminRef `json:"verified_by"`
	ConsentAt      *time.Time      `json:"consent_at"`
	ConsentTnC     *string         `json:"consent_tnc_version"`
	ConsentPrivacy *string         `json:"consent_privacy_version"`
	Balance        balance         `json:"balance"`
	Mappings       []mappingItem   `json:"mappings"`
	RecentLedger   []ledgerRow     `json:"recent_ledger"`
	HiddenByScope  bool            `json:"partially_hidden_by_scope"`
	Notes          []memberNote    `json:"notes"`
}

// memberNote: catatan internal admin (dokumen 49 P-2, DP-3). Tidak pernah dikirim ke aplikasi member.
type memberNote struct {
	ID        uuid.UUID      `json:"id"`
	Body      string         `json:"body"`
	CreatedAt time.Time      `json:"created_at"`
	CreatedBy admin.AdminRef `json:"created_by"`
}

const noteCols = `n.public_id, n.body, n.created_at, a.public_id, a.name FROM member_notes n
	JOIN admin_users a ON a.id = n.created_by_admin_id`

func scanNote(r pgx.CollectableRow) (memberNote, error) {
	var n memberNote
	err := r.Scan(&n.ID, &n.Body, &n.CreatedAt, &n.CreatedBy.ID, &n.CreatedBy.Name)
	return n, err
}

type balance struct {
	Pending          int64 `json:"pending"`
	Available        int64 `json:"available"`
	Debt             int64 `json:"debt"`
	LifetimeEarned   int64 `json:"lifetime_earned"`
	LifetimeRedeemed int64 `json:"lifetime_redeemed"`
	LifetimeExpired  int64 `json:"lifetime_expired"`
	LifetimeReversed int64 `json:"lifetime_reversed"`
}

func (s *Service) handleMember(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	pub, err := uuid.Parse(chi.URLParam(r, "member_id"))
	if err != nil {
		return httpx.ErrNotFound()
	}
	sc := scopeIDs(ctx)
	var d memberDetail
	var msID int64
	var phone string
	var vbID *uuid.UUID
	var vbName *string
	err = s.pool.QueryRow(ctx, `SELECT ms.id, u.public_id, ms.membership_number, u.name, u.phone_e164, u.email,
		  u.account_status, ms.category, ms.category_source, ms.company_name, ms.pic_name, ms.address,
		  ms.distribution_area, ms.joined_at, ms.verified_at, a.public_id, a.name, u.consent_at,
		  u.consent_tnc_version, u.consent_privacy_version
		FROM member_users u JOIN memberships ms ON ms.member_user_id = u.id
		LEFT JOIN admin_users a ON a.id = ms.verified_by_admin_id
		WHERE u.public_id = $2 AND u.anonymized_at IS NULL AND `+memberScope, sc, pub).Scan(
		&msID, &d.ID, &d.Number, &d.Name, &phone, &d.Email, &d.Status, &d.Category, &d.CategorySource, &d.CompanyName,
		&d.PICName, &d.Address, &d.Area, &d.JoinedAt, &d.VerifiedAt, &vbID, &vbName, &d.ConsentAt, &d.ConsentTnC,
		&d.ConsentPrivacy)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.ErrNotFound()
	}
	if err != nil {
		return err
	}
	d.PhoneMasked = members.MaskPhone(phone)
	if vbID != nil && vbName != nil {
		d.VerifiedBy = &admin.AdminRef{ID: *vbID, Name: *vbName}
	}
	if err := s.pool.QueryRow(ctx, `SELECT pending, available, point_debt, lifetime_earned, lifetime_redeemed,
		  lifetime_expired, lifetime_reversed FROM point_balances WHERE membership_id = $1 AND point_type = 'REWARD'`,
		msID).Scan(&d.Balance.Pending, &d.Balance.Available, &d.Balance.Debt, &d.Balance.LifetimeEarned,
		&d.Balance.LifetimeRedeemed, &d.Balance.LifetimeExpired, &d.Balance.LifetimeReversed); err != nil &&
		!errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	rows, err := s.pool.Query(ctx, `SELECT m.public_id, m.status, m.match_method, db.public_id, db.alias,
		  m.customer_no_snapshot, m.submitted_at, m.linked_at, m.unlinked_at
		FROM membership_customer_mappings m JOIN accurate_databases db ON db.id = m.accurate_database_id
		WHERE m.membership_id = $1 AND ($2::bigint[] IS NULL OR m.accurate_database_id = ANY($2))
		ORDER BY m.submitted_at DESC, m.id DESC`, msID, sc)
	if err != nil {
		return err
	}
	d.Mappings, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (mappingItem, error) {
		var m mappingItem
		err := r.Scan(&m.ID, &m.Status, &m.Method, &m.Company.DatabaseID, &m.Company.Name, &m.CustomerNo,
			&m.SubmittedAt, &m.LinkedAt, &m.UnlinkedAt)
		return m, err
	})
	if err != nil {
		return err
	}
	if d.Mappings == nil {
		d.Mappings = []mappingItem{}
	}
	if sc != nil {
		var hidden bool
		if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM membership_customer_mappings
			WHERE membership_id = $1 AND NOT (accurate_database_id = ANY($2)))`, msID, sc).Scan(&hidden); err != nil {
			return err
		}
		d.HiddenByScope = hidden
	}
	d.RecentLedger, _, err = s.ledger(ctx, ledgerFilter{scope: sc, membershipID: &msID}, 1, 10, false)
	if err != nil {
		return err
	}
	rows, err = s.pool.Query(ctx, `SELECT `+noteCols+` WHERE n.membership_id = $1 ORDER BY n.created_at DESC, n.id DESC
		LIMIT 200`, msID)
	if err != nil {
		return err
	}
	if d.Notes, err = pgx.CollectRows(rows, scanNote); err != nil {
		return err
	}
	if d.Notes == nil {
		d.Notes = []memberNote{}
	}
	httpx.Data(w, 200, d, nil)
	return nil
}

// ---------- A-17 dan A-18: ledger poin ----------

var entryTypes = []string{"EARNING", "ACTIVATION", "DEACTIVATION", "REDEMPTION", "REDEMPTION_REVERSAL", "BONUS",
	"ADJUSTMENT", "REVERSAL", "EXPIRATION", "DEBT_RECORDED", "DEBT_OFFSET", "FORFEITURE"}
var sourceTypes = []string{"ACCRUAL", "REDEMPTION", "MANUAL_ADJUSTMENT", "EXPIRY", "BONUS", "ACCOUNT_DELETION"}

type ledgerRow struct {
	ID         uuid.UUID         `json:"id"`
	CreatedAt  time.Time         `json:"created_at"`
	Member     memberRef         `json:"member"`
	EntryType  string            `json:"entry_type"`
	Bucket     string            `json:"bucket"`
	Points     int64             `json:"points"`
	After      int64             `json:"bucket_balance_after"`
	SourceType string            `json:"source_type"`
	Company    *admin.CompanyRef `json:"company"`
	DO         *struct {
		ID     uuid.UUID `json:"id"`
		Number string    `json:"number"`
	} `json:"delivery_order"`
	DocumentNo *string         `json:"related_document_no"`
	Reason     *string         `json:"reason"`
	ByType     string          `json:"created_by_type"`
	ByAdmin    *admin.AdminRef `json:"created_by_admin"`
}

type ledgerFilter struct {
	scope        []int64
	membershipID *int64
	memberPub    *uuid.UUID
	dbID         *int64
	entryType    *string
	sources      []string
	q            string
	from, to     *time.Time
}

// Ledger untuk admin dengan data scope hanya memuat baris yang membawa database dalam cakupannya.
func (s *Service) ledger(ctx context.Context, f ledgerFilter, page, size int, count bool) ([]ledgerRow, int, error) {
	where := ` FROM point_ledger l
		JOIN memberships ms ON ms.id = l.membership_id JOIN member_users u ON u.id = ms.member_user_id
		LEFT JOIN accurate_databases db ON db.id = l.accurate_database_id
		LEFT JOIN delivery_orders d ON d.id = l.delivery_order_id
		LEFT JOIN admin_users a ON l.created_by_type = 'ADMIN' AND a.id = l.created_by_id
		WHERE ($1::bigint[] IS NULL OR l.accurate_database_id = ANY($1))
		  AND ($2::bigint IS NULL OR l.membership_id = $2)
		  AND ($3::uuid IS NULL OR u.public_id = $3)
		  AND ($4::bigint IS NULL OR l.accurate_database_id = $4)
		  AND ($5::text IS NULL OR l.entry_type = $5)
		  AND ($6::text[] IS NULL OR l.source_type = ANY($6))
		  AND ($7 = '' OR u.name ILIKE '%' || $7 || '%' OR ms.membership_number ILIKE '%' || $7 || '%'
		       OR d.do_number ILIKE '%' || $7 || '%' OR l.related_document_no ILIKE '%' || $7 || '%')
		  AND ($8::date IS NULL OR l.created_at >= $8::date)
		  AND ($9::date IS NULL OR l.created_at < $9::date + 1)`
	var sources any
	if f.sources != nil {
		sources = f.sources
	}
	args := []any{f.scope, f.membershipID, f.memberPub, f.dbID, f.entryType, sources, f.q, f.from, f.to}
	total := 0
	if count {
		if err := s.pool.QueryRow(ctx, `SELECT count(*)`+where, args...).Scan(&total); err != nil {
			return nil, 0, err
		}
	}
	rows, err := s.pool.Query(ctx, `SELECT l.ledger_uid, l.created_at, u.public_id, u.name, ms.membership_number,
		  l.entry_type, l.bucket, l.points, l.bucket_balance_after, l.source_type, db.public_id, db.alias,
		  d.public_id, d.do_number, l.related_document_no, l.reason, l.created_by_type, a.public_id, a.name`+where+`
		ORDER BY l.created_at DESC, l.id DESC LIMIT $10 OFFSET $11`, append(args, size, (page-1)*size)...)
	if err != nil {
		return nil, 0, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (ledgerRow, error) {
		var x ledgerRow
		var number string
		var dbID, doID, aID *uuid.UUID
		var dbName, doNo, aName *string
		err := r.Scan(&x.ID, &x.CreatedAt, &x.Member.ID, &x.Member.Name, &number, &x.EntryType, &x.Bucket, &x.Points,
			&x.After, &x.SourceType, &dbID, &dbName, &doID, &doNo, &x.DocumentNo, &x.Reason, &x.ByType, &aID, &aName)
		x.Member.Number = &number
		x.Company = companyOf(dbID, dbName)
		if doID != nil && doNo != nil {
			x.DO = &struct {
				ID     uuid.UUID `json:"id"`
				Number string    `json:"number"`
			}{*doID, *doNo}
		}
		if aID != nil && aName != nil {
			x.ByAdmin = &admin.AdminRef{ID: *aID, Name: *aName}
		}
		return x, err
	})
	if out == nil {
		out = []ledgerRow{}
	}
	return out, total, err
}

func (s *Service) handleLedger(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	page, size, err := httpx.Page(r)
	if err != nil {
		return err
	}
	f := ledgerFilter{scope: scopeIDs(ctx)}
	if f.q, err = searchText(r); err != nil {
		return err
	}
	if v := r.URL.Query().Get("member_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			return httpx.Fields{"member_id": "INVALID"}.Err()
		}
		f.memberPub = &id
	}
	if f.dbID, _, err = s.dbFilter(ctx, r, false); err != nil {
		return err
	}
	if f.entryType, err = oneOf(r, "entry_type", entryTypes...); err != nil {
		return err
	}
	if v := strings.TrimSpace(r.URL.Query().Get("source_type")); v != "" {
		for _, p := range strings.Split(v, ",") {
			ok := false
			for _, a := range sourceTypes {
				ok = ok || p == a
			}
			if !ok {
				return httpx.Fields{"source_type": "INVALID"}.Err()
			}
			f.sources = append(f.sources, p)
		}
	}
	if f.from, err = dateQuery(r, "from"); err != nil {
		return err
	}
	if f.to, err = dateQuery(r, "to"); err != nil {
		return err
	}
	if f.from != nil && f.to != nil && f.to.Before(*f.from) {
		return httpx.Fields{"to": "BEFORE_FROM"}.Err()
	}
	out, total, err := s.ledger(ctx, f, page, size, true)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, httpx.PageMeta{Page: page, PageSize: size, Total: total})
	return nil
}

// ---------- A-16: DO yang menunggu validasi manual ----------

type awaitingRow struct {
	DO struct {
		ID     uuid.UUID `json:"id"`
		Number string    `json:"number"`
		Date   string    `json:"trans_date"`
	} `json:"delivery_order"`
	Company      admin.CompanyRef `json:"company"`
	Member       memberRef        `json:"member"`
	Program      string           `json:"program"`
	Eligible     float64          `json:"eligible_amount"`
	TargetPoints int64            `json:"target_points"`
	Since        time.Time        `json:"pending_since"`
}

func (s *Service) handleAwaiting(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	page, size, err := httpx.Page(r)
	if err != nil {
		return err
	}
	sc := scopeIDs(ctx)
	var manualPrograms int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM loyalty_programs WHERE activation_basis = 'MANUAL'
		AND status <> 'DRAFT'`).Scan(&manualPrograms); err != nil {
		return err
	}
	const from = ` FROM point_accruals a JOIN loyalty_programs p ON p.id = a.program_id
		JOIN delivery_orders d ON d.id = a.delivery_order_id JOIN accurate_databases db ON db.id = a.accurate_database_id
		JOIN memberships ms ON ms.id = a.membership_id JOIN member_users u ON u.id = ms.member_user_id
		WHERE a.state = 'PENDING' AND p.activation_basis = 'MANUAL' AND a.manually_validated_at IS NULL
		  AND ($1::bigint[] IS NULL OR a.accurate_database_id = ANY($1))`
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*)`+from, sc).Scan(&total); err != nil {
		return err
	}
	rows, err := s.pool.Query(ctx, `SELECT d.public_id, d.do_number, to_char(d.trans_date, 'YYYY-MM-DD'), db.public_id,
		  db.alias, u.public_id, u.name, ms.membership_number, p.name, a.eligible_amount::float8, a.target_points,
		  a.created_at`+from+` ORDER BY a.created_at, a.id LIMIT $2 OFFSET $3`, sc, size, (page-1)*size)
	if err != nil {
		return err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (awaitingRow, error) {
		var x awaitingRow
		var no string
		err := r.Scan(&x.DO.ID, &x.DO.Number, &x.DO.Date, &x.Company.DatabaseID, &x.Company.Name, &x.Member.ID,
			&x.Member.Name, &no, &x.Program, &x.Eligible, &x.TargetPoints, &x.Since)
		x.Member.Number = &no
		return x, err
	})
	if err != nil {
		return err
	}
	if out == nil {
		out = []awaitingRow{}
	}
	httpx.Data(w, 200, out, map[string]any{"page": page, "page_size": size, "total": total,
		"manual_programs": manualPrograms})
	return nil
}

// ---------- A-12: riwayat mapping ----------

var mappingStatuses = []string{"PENDING_VERIFICATION", "WAITING_MEMBER_DOCUMENT", "LINKED", "REJECTED", "SUSPENDED", "UNLINKED"}

type historyRow struct {
	ID         int64            `json:"-"`
	At         time.Time        `json:"created_at"`
	MappingID  uuid.UUID        `json:"mapping_id"`
	Member     memberRef        `json:"member"`
	Company    admin.CompanyRef `json:"company"`
	CustomerNo *string          `json:"customer_no"`
	From       *string          `json:"from_status"`
	To         string           `json:"to_status"`
	ActorType  string           `json:"actor_type"`
	Admin      *admin.AdminRef  `json:"actor_admin"`
	Note       *string          `json:"note"`
}

func (s *Service) handleMappingHistory(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	page, size, err := httpx.Page(r)
	if err != nil {
		return err
	}
	q, err := searchText(r)
	if err != nil {
		return err
	}
	to, err := oneOf(r, "to_status", mappingStatuses...)
	if err != nil {
		return err
	}
	actor, err := oneOf(r, "actor_type", "ADMIN", "MEMBER", "SYSTEM")
	if err != nil {
		return err
	}
	dbID, _, err := s.dbFilter(ctx, r, false)
	if err != nil {
		return err
	}
	from, err := dateQuery(r, "from")
	if err != nil {
		return err
	}
	until, err := dateQuery(r, "to")
	if err != nil {
		return err
	}
	const where = ` FROM mapping_history h JOIN membership_customer_mappings m ON m.id = h.mapping_id
		JOIN accurate_databases db ON db.id = m.accurate_database_id
		JOIN memberships ms ON ms.id = m.membership_id JOIN member_users u ON u.id = ms.member_user_id
		LEFT JOIN admin_users a ON h.actor_type = 'ADMIN' AND a.id = h.actor_id
		WHERE ($1::bigint[] IS NULL OR m.accurate_database_id = ANY($1))
		  AND ($2 = '' OR u.name ILIKE '%' || $2 || '%' OR ms.membership_number ILIKE '%' || $2 || '%'
		       OR m.customer_no_snapshot ILIKE '%' || $2 || '%')
		  AND ($3::text IS NULL OR h.to_status = $3) AND ($4::text IS NULL OR h.actor_type = $4)
		  AND ($5::bigint IS NULL OR m.accurate_database_id = $5)
		  AND ($6::date IS NULL OR h.created_at >= $6::date) AND ($7::date IS NULL OR h.created_at < $7::date + 1)`
	args := []any{scopeIDs(ctx), q, to, actor, dbID, from, until}
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*)`+where, args...).Scan(&total); err != nil {
		return err
	}
	rows, err := s.pool.Query(ctx, `SELECT h.id, h.created_at, m.public_id, u.public_id, u.name, ms.membership_number,
		  db.public_id, db.alias, m.customer_no_snapshot, h.from_status, h.to_status, h.actor_type, a.public_id, a.name,
		  h.note`+where+` ORDER BY h.created_at DESC, h.id DESC LIMIT $8 OFFSET $9`,
		append(args, size, (page-1)*size)...)
	if err != nil {
		return err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (historyRow, error) {
		var x historyRow
		var no string
		var aID *uuid.UUID
		var aName *string
		err := r.Scan(&x.ID, &x.At, &x.MappingID, &x.Member.ID, &x.Member.Name, &no, &x.Company.DatabaseID,
			&x.Company.Name, &x.CustomerNo, &x.From, &x.To, &x.ActorType, &aID, &aName, &x.Note)
		x.Member.Number = &no
		if aID != nil && aName != nil {
			x.Admin = &admin.AdminRef{ID: *aID, Name: *aName}
		}
		return x, err
	})
	if err != nil {
		return err
	}
	if out == nil {
		out = []historyRow{}
	}
	httpx.Data(w, 200, out, httpx.PageMeta{Page: page, PageSize: size, Total: total})
	return nil
}

// ---------- A-10: konflik dan duplikat ----------
//
// Dua jenis kasus, dihitung dari data mapping yang ada (tidak ada tabel kasus terpisah):
//   CUSTOMER_MULTI_MEMBER: satu customer Accurate pernah diajukan oleh lebih dari satu member.
//   MEMBER_MULTI_CUSTOMER: satu member punya lebih dari satu customer yang sedang berjalan di perusahaan yang sama
//                          (indikasi customer ganda di Accurate).

type claim struct {
	MappingID   uuid.UUID  `json:"mapping_id"`
	Member      memberRef  `json:"member"`
	CustomerNo  *string    `json:"customer_no"`
	Status      string     `json:"status"`
	SubmittedAt time.Time  `json:"submitted_at"`
	LinkedAt    *time.Time `json:"linked_at"`
}

type dupCase struct {
	Kind         string           `json:"kind"`
	Company      admin.CompanyRef `json:"company"`
	CustomerNo   *string          `json:"customer_no,omitempty"`
	CustomerName *string          `json:"customer_name,omitempty"`
	Member       *memberRef       `json:"member,omitempty"`
	LastActivity time.Time        `json:"last_activity_at"`
	Claims       []claim          `json:"claims"`
}

func (s *Service) handleDuplicates(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	kind, err := oneOf(r, "kind", "CUSTOMER_MULTI_MEMBER", "MEMBER_MULTI_CUSTOMER")
	if err != nil {
		return err
	}
	dbID, _, err := s.dbFilter(ctx, r, false)
	if err != nil {
		return err
	}
	sc := scopeIDs(ctx)
	rows, err := s.pool.Query(ctx, `
		WITH base AS (
		  SELECT m.*, u.public_id AS member_pub, u.name AS member_name, ms.membership_number
		  FROM membership_customer_mappings m JOIN memberships ms ON ms.id = m.membership_id
		  JOIN member_users u ON u.id = ms.member_user_id
		  WHERE ($1::bigint[] IS NULL OR m.accurate_database_id = ANY($1))
		    AND ($2::bigint IS NULL OR m.accurate_database_id = $2)),
		cust AS (
		  SELECT 'CUSTOMER_MULTI_MEMBER' AS kind, accurate_database_id AS db_id, accurate_customer_id AS cust_id,
		         NULL::bigint AS ms_id
		  FROM base GROUP BY accurate_database_id, accurate_customer_id HAVING count(DISTINCT membership_id) > 1),
		mem AS (
		  SELECT 'MEMBER_MULTI_CUSTOMER', accurate_database_id, NULL::bigint, membership_id
		  FROM base WHERE status IN ('PENDING_VERIFICATION','WAITING_MEMBER_DOCUMENT','LINKED','SUSPENDED')
		  GROUP BY accurate_database_id, membership_id HAVING count(DISTINCT accurate_customer_id) > 1),
		cases AS (SELECT * FROM cust UNION ALL SELECT * FROM mem)
		SELECT c.kind, db.public_id, db.alias, ac.customer_no, ac.name, b.public_id, b.member_pub, b.member_name,
		       b.membership_number, b.customer_no_snapshot, b.status, b.submitted_at, b.linked_at, c.cust_id, c.ms_id
		FROM cases c JOIN accurate_databases db ON db.id = c.db_id
		JOIN base b ON b.accurate_database_id = c.db_id
		  AND ((c.cust_id IS NOT NULL AND b.accurate_customer_id = c.cust_id)
		    OR (c.ms_id IS NOT NULL AND b.membership_id = c.ms_id
		        AND b.status IN ('PENDING_VERIFICATION','WAITING_MEMBER_DOCUMENT','LINKED','SUSPENDED')))
		LEFT JOIN accurate_customers ac ON c.cust_id IS NOT NULL AND ac.accurate_database_id = c.db_id
		  AND ac.accurate_customer_id = c.cust_id
		WHERE ($3::text IS NULL OR c.kind = $3)
		ORDER BY c.kind, db.alias, c.cust_id NULLS LAST, c.ms_id NULLS LAST, b.submitted_at`, sc, dbID, kind)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []*dupCase{}
	keys := map[string]*dupCase{}
	for rows.Next() {
		var k, dbName, memberName, number, status string
		var dbPub, mapPub, memberPub uuid.UUID
		var custNo, custName, snap *string
		var submitted time.Time
		var linked *time.Time
		var custID, msID *int64
		if err := rows.Scan(&k, &dbPub, &dbName, &custNo, &custName, &mapPub, &memberPub, &memberName, &number, &snap,
			&status, &submitted, &linked, &custID, &msID); err != nil {
			return err
		}
		key := k + dbPub.String()
		if custID != nil {
			key += "c" + strconv.FormatInt(*custID, 10)
		} else if msID != nil {
			key += "m" + strconv.FormatInt(*msID, 10)
		}
		c := keys[key]
		if c == nil {
			c = &dupCase{Kind: k, Company: admin.CompanyRef{DatabaseID: dbPub, Name: dbName}, Claims: []claim{}}
			if custID != nil {
				c.CustomerNo, c.CustomerName = custNo, custName
				if c.CustomerNo == nil {
					c.CustomerNo = snap
				}
			} else {
				c.Member = &memberRef{ID: memberPub, Name: memberName, Number: ptr(number)}
			}
			keys[key] = c
			out = append(out, c)
		}
		c.Claims = append(c.Claims, claim{MappingID: mapPub, Member: memberRef{ID: memberPub, Name: memberName,
			Number: ptr(number)}, CustomerNo: snap, Status: status, SubmittedAt: submitted, LinkedAt: linked})
		if submitted.After(c.LastActivity) {
			c.LastActivity = submitted
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	httpx.Data(w, 200, out, map[string]any{"total": len(out)})
	return nil
}

// ---------- A-11: customer Accurate per database ----------

type customerRow struct {
	ID           int64   `json:"id"` // accurate_customer_id
	CustomerNo   *string `json:"customer_no"`
	Name         string  `json:"name"`
	CategoryName *string `json:"category_name"`
	PhoneMasked  *string `json:"phone_masked"`
	Branch       *string `json:"branch_name"`
	Suspended    bool    `json:"suspended"`
	Mapping      *struct {
		ID     uuid.UUID `json:"id"`
		Status string    `json:"status"`
		Member memberRef `json:"member"`
	} `json:"mapping"`
}

func (s *Service) handleCustomerBrowse(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	page, size, err := httpx.Page(r)
	if err != nil {
		return err
	}
	dbID, company, err := s.dbFilter(ctx, r, true)
	if err != nil {
		return err
	}
	q, err := searchText(r)
	if err != nil {
		return err
	}
	mapped, err := oneOf(r, "mapping", "MAPPED", "UNMAPPED")
	if err != nil {
		return err
	}
	const where = ` FROM accurate_customers c
		LEFT JOIN membership_customer_mappings m ON m.accurate_database_id = c.accurate_database_id
		  AND m.accurate_customer_id = c.accurate_customer_id
		  AND m.status IN ('PENDING_VERIFICATION','WAITING_MEMBER_DOCUMENT','LINKED','SUSPENDED')
		LEFT JOIN memberships ms ON ms.id = m.membership_id LEFT JOIN member_users u ON u.id = ms.member_user_id
		WHERE c.accurate_database_id = $1 AND NOT c.deleted_in_source
		  AND ($2 = '' OR c.name ILIKE '%' || $2 || '%' OR c.customer_no ILIKE '%' || $2 || '%')`
	counts := map[string]int{}
	var all, withMap int
	if err := s.pool.QueryRow(ctx, `SELECT count(*), count(m.id)`+where, dbID, q).Scan(&all, &withMap); err != nil {
		return err
	}
	counts["ALL"], counts["MAPPED"], counts["UNMAPPED"] = all, withMap, all-withMap
	filter := ` AND ($3::text IS NULL OR ($3 = 'MAPPED') = (m.id IS NOT NULL))`
	total := all
	if mapped != nil {
		total = counts[*mapped]
	}
	rows, err := s.pool.Query(ctx, `SELECT c.accurate_customer_id, c.customer_no, c.name, c.category_name,
		  COALESCE(c.mobile_phone_e164, c.whatsapp_no_e164), c.branch_name, c.suspended, m.public_id, m.status,
		  u.public_id, u.name, ms.membership_number`+where+filter+`
		ORDER BY c.name, c.id LIMIT $4 OFFSET $5`, dbID, q, mapped, size, (page-1)*size)
	if err != nil {
		return err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (customerRow, error) {
		var x customerRow
		var phone, mStatus, mName, mNo *string
		var mID, uID *uuid.UUID
		err := r.Scan(&x.ID, &x.CustomerNo, &x.Name, &x.CategoryName, &phone, &x.Branch, &x.Suspended, &mID, &mStatus,
			&uID, &mName, &mNo)
		x.PhoneMasked = maskPtr(phone)
		if mID != nil && mStatus != nil && uID != nil && mName != nil {
			x.Mapping = &struct {
				ID     uuid.UUID `json:"id"`
				Status string    `json:"status"`
				Member memberRef `json:"member"`
			}{*mID, *mStatus, memberRef{ID: *uID, Name: *mName, Number: mNo}}
		}
		return x, err
	})
	if err != nil {
		return err
	}
	if out == nil {
		out = []customerRow{}
	}
	httpx.Data(w, 200, out, map[string]any{"page": page, "page_size": size, "total": total, "counts": counts,
		"company": company})
	return nil
}
