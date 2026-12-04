package mapping

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/members"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/points"
)

// row: satu mapping untuk layar admin.
type row struct {
	ID          int64
	PublicID    uuid.UUID
	Status      string
	Method      string
	SubmittedAt time.Time
	NoResponse  bool
	DueAt       *time.Time
	DocNote     *string
	CustomerNo  *string
	CustID      int64
	DBID        int64
	DBPublic    uuid.UUID
	DBName      string
	DBActive    bool
	DBSuccess   *time.Time
	DBFailed    *time.Time
	MemberUser  int64
	Membership  int64
	MemberPub   uuid.UUID
	MemberName  string
	Category    string
	Phone       string
	CompanyName *string
	PICName     *string
	Address     *string
	LinkedAt    *time.Time
}

const rowCols = `m.id, m.public_id, m.status, m.match_method, m.submitted_at, m.no_response, m.document_due_at,
	m.document_request_note, m.customer_no_snapshot, m.accurate_customer_id, db.id, db.public_id, db.alias,
	db.integration_status = 'ACTIVE', db.last_success_sync_at, db.last_failed_sync_at, u.id, ms.id, u.public_id, u.name,
	ms.category, u.phone_e164, ms.company_name, ms.pic_name, ms.address, m.linked_at`

const rowFrom = ` FROM membership_customer_mappings m
	JOIN accurate_databases db ON db.id = m.accurate_database_id
	JOIN memberships ms ON ms.id = m.membership_id
	JOIN member_users u ON u.id = ms.member_user_id `

func scanRow(r pgx.Row) (*row, error) {
	x := &row{}
	err := r.Scan(&x.ID, &x.PublicID, &x.Status, &x.Method, &x.SubmittedAt, &x.NoResponse, &x.DueAt, &x.DocNote,
		&x.CustomerNo, &x.CustID, &x.DBID, &x.DBPublic, &x.DBName, &x.DBActive, &x.DBSuccess, &x.DBFailed, &x.MemberUser,
		&x.Membership, &x.MemberPub, &x.MemberName, &x.Category, &x.Phone, &x.CompanyName, &x.PICName, &x.Address, &x.LinkedAt)
	return x, err
}

type summary struct {
	ID     uuid.UUID `json:"id"`
	Status string    `json:"status"`
	Member struct {
		ID       uuid.UUID `json:"id"`
		Name     string    `json:"name"`
		Category string    `json:"category"`
	} `json:"member"`
	Company     admin.CompanyRef `json:"company"`
	CustomerNo  *string          `json:"customer_no"`
	Method      string           `json:"match_method"`
	SubmittedAt time.Time        `json:"submitted_at"`
	NoResponse  bool             `json:"no_response"`
	DueAt       *time.Time       `json:"document_due_at"`
	HasConflict bool             `json:"has_conflict"`
}

func (x *row) summary() summary {
	s := summary{ID: x.PublicID, Status: x.Status, Company: admin.CompanyRef{DatabaseID: x.DBPublic, Name: x.DBName},
		CustomerNo: x.CustomerNo, Method: x.Method, SubmittedAt: x.SubmittedAt.UTC(), NoResponse: x.NoResponse, DueAt: x.DueAt}
	s.Member.ID, s.Member.Name, s.Member.Category = x.MemberPub, x.MemberName, x.Category
	return s
}

func scopeArg(p *admin.Principal) []int64 {
	if p.AllDatabases {
		return nil
	}
	if p.DBIDs == nil {
		return []int64{}
	}
	return p.DBIDs
}

var mappingStatuses = map[string]bool{"PENDING_VERIFICATION": true, "WAITING_MEMBER_DOCUMENT": true, "LINKED": true,
	"REJECTED": true, "SUSPENDED": true, "UNLINKED": true}

// handleAdminList: antrean A-03.1, bawaan terlama dulu (RX-1). Tanpa filter status: Antrean verifikasi.
func (s *Service) handleAdminList(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	page, size, err := httpx.Page(r)
	if err != nil {
		return err
	}
	q := r.URL.Query()
	status := q.Get("status")
	if status == "" {
		status = "PENDING_VERIFICATION"
	} else if !mappingStatuses[status] {
		return httpx.Fields{"status": "INVALID"}.Err()
	}
	var noResp *bool
	switch q.Get("no_response") {
	case "":
	case "true":
		noResp = new(bool)
		*noResp = true
	case "false":
		noResp = new(bool)
	default:
		return httpx.Fields{"no_response": "INVALID"}.Err()
	}
	order := "m.submitted_at ASC, m.id ASC"
	switch q.Get("sort") {
	case "", "OLDEST":
	case "NEWEST":
		order = "m.submitted_at DESC, m.id DESC"
	default:
		return httpx.Fields{"sort": "INVALID"}.Err()
	}
	search := strings.TrimSpace(q.Get("q"))
	if utf8.RuneCountInString(search) > 100 {
		return httpx.Fields{"q": "TOO_LONG"}.Err()
	}
	var dbID *int64
	if v := q.Get("database_id"); v != "" {
		pub, err := uuid.Parse(v)
		if err != nil {
			return httpx.Fields{"database_id": "INVALID"}.Err()
		}
		var id int64
		err = s.pool.QueryRow(ctx, `SELECT id FROM accurate_databases WHERE public_id = $1`, pub).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && !p.InScope(id)) {
			return httpx.ErrNotFound()
		}
		if err != nil {
			return err
		}
		dbID = &id
	}
	where := `WHERE ($1::bigint[] IS NULL OR m.accurate_database_id = ANY($1)) AND ($2::bigint IS NULL OR m.accurate_database_id = $2)
		AND m.status = $3 AND ($4::boolean IS NULL OR m.no_response = $4)
		AND ($5 = '' OR u.name ILIKE '%' || $5 || '%' OR m.customer_no_snapshot ILIKE '%' || $5 || '%'
		  OR EXISTS (SELECT 1 FROM accurate_customers c WHERE c.accurate_database_id = m.accurate_database_id
		    AND c.accurate_customer_id = m.accurate_customer_id AND c.name ILIKE '%' || $5 || '%'))`
	args := []any{scopeArg(p), dbID, status, noResp, escapeLike(search)}
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*)`+rowFrom+where, args...).Scan(&total); err != nil {
		return err
	}
	rows, err := s.pool.Query(ctx, `SELECT `+rowCols+rowFrom+where+` ORDER BY `+order+` LIMIT $6 OFFSET $7`,
		append(args, size, (page-1)*size)...)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (summary, error) {
		x, err := scanRow(r)
		if err != nil {
			return summary{}, err
		}
		return x.summary(), nil
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, list, httpx.PageMeta{Page: page, PageSize: size, Total: total})
	return nil
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// mappingParam: mapping dari path; di luar data scope → 404 (RD-5).
func (s *Service) mappingParam(ctx context.Context, q db.Q, r *http.Request, lock bool) (*row, error) {
	pub, err := uuid.Parse(chi.URLParam(r, "mapping_id"))
	if err != nil {
		return nil, httpx.ErrNotFound()
	}
	return s.mappingBy(ctx, q, `m.public_id = $1`, lock, pub)
}

func (s *Service) mappingBy(ctx context.Context, q db.Q, cond string, lock bool, args ...any) (*row, error) {
	sql := `SELECT ` + rowCols + rowFrom + `WHERE ` + cond
	if lock {
		sql += ` FOR UPDATE OF m`
	}
	x, err := scanRow(q.QueryRow(ctx, sql, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, httpx.ErrNotFound()
	}
	if err != nil {
		return nil, err
	}
	if p := admin.PrincipalFrom(ctx); p != nil && !p.InScope(x.DBID) {
		return nil, httpx.ErrNotFound()
	}
	return x, nil
}

type check struct {
	Code   string `json:"code"`
	Result string `json:"result"`
}

type impact struct {
	DOs            int   `json:"claimable_delivery_orders"`
	Points         int64 `json:"claimable_points"`
	Outside        int   `json:"outside_claim_window_delivery_orders"`
	RequiresSecond bool  `json:"requires_second_approval"`
}

type detail struct {
	summary
	MemberData struct {
		PhoneMasked string  `json:"phone_masked"`
		CompanyName *string `json:"company_name"`
		PICName     *string `json:"pic_name"`
		Address     *string `json:"address"`
		Note        *string `json:"note"`
	} `json:"member_data"`
	Accurate *struct {
		CustomerNo   *string   `json:"customer_no"`
		Name         string    `json:"name"`
		PhoneMasked  *string   `json:"phone_masked"`
		Address      *string   `json:"address"`
		CategoryName *string   `json:"category_name"`
		Suspended    bool      `json:"suspended"`
		DataAsOf     time.Time `json:"data_as_of"`
	} `json:"accurate_data"`
	Evidence []evidence `json:"evidence"`
	Checks   []check    `json:"checks"`
	Impact   impact     `json:"impact"`
	Conflict *struct {
		OtherMappingID uuid.UUID `json:"other_mapping_id"`
		OtherMember    string    `json:"other_member_name"`
	} `json:"conflict"`
	Blocking         []string    `json:"blocking_reasons"`
	History          []histEntry `json:"history"`
	PendingApprovals []any       `json:"pending_approvals"`
	// Tambahan I-4a (dokumen 34): pesan permintaan dokumen yang dilihat member (M-09b).
	DocumentRequestMessage *string `json:"document_request_message"`
}

type evidence struct {
	ID         uuid.UUID `json:"id"`
	Round      int       `json:"submission_round"`
	UploadedAt time.Time `json:"uploaded_at"`
}

type histEntry struct {
	From  *string   `json:"from_status"`
	To    string    `json:"to_status"`
	Actor *string   `json:"actor_name"`
	Note  *string   `json:"note"`
	At    time.Time `json:"at"`
}

// blocking: alasan Setujui ditolak (kontrak blocking_reasons).
func (s *Service) blocking(ctx context.Context, q db.Q, x *row) ([]string, error) {
	out := []string{}
	if x.Status != "PENDING_VERIFICATION" {
		out = append(out, "STATUS_NOT_PENDING")
	}
	if !x.DBActive {
		out = append(out, "DATABASE_NOT_ACTIVE")
	}
	ex, err := excludedNow(ctx, q, x.DBID, x.CustID, dateOf(s.now()))
	if err != nil {
		return nil, err
	}
	if ex {
		out = append(out, "CUSTOMER_EXCLUDED")
	}
	return out, nil
}

func (s *Service) detail(ctx context.Context, q db.Q, x *row) (*detail, error) {
	d := &detail{summary: x.summary(), Evidence: []evidence{}, Checks: []check{}, History: []histEntry{}, PendingApprovals: []any{}}
	d.MemberData.PhoneMasked = members.MaskPhone(x.Phone)
	d.MemberData.CompanyName, d.MemberData.PICName, d.MemberData.Address = x.CompanyName, x.PICName, x.Address
	if err := q.QueryRow(ctx, `SELECT note FROM mapping_history WHERE mapping_id = $1 AND actor_type = 'MEMBER' AND note IS NOT NULL
		ORDER BY created_at LIMIT 1`, x.ID).Scan(&d.MemberData.Note); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if x.Status == "WAITING_MEMBER_DOCUMENT" {
		d.DocumentRequestMessage = x.DocNote
	}
	c, err := scanCustomer(q.QueryRow(ctx, `SELECT `+customerCols+customerFrom+`WHERE c.accurate_database_id = $1
		AND c.accurate_customer_id = $2`, x.DBID, x.CustID))
	var addr, cat *string
	if err == nil {
		if err := q.QueryRow(ctx, `SELECT address, category_name FROM accurate_customers WHERE id = $1`, c.RowID).Scan(&addr, &cat); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	// Pemeriksaan otomatis (A-03 §3 butir 3: kecocokan nama hanya informasi, tidak dipakai untuk keputusan).
	add := func(code, res string) { d.Checks = append(d.Checks, check{code, res}) }
	stale := x.DBFailed != nil && (x.DBSuccess == nil || x.DBFailed.After(*x.DBSuccess))
	if c != nil && err == nil {
		asOf := c.SyncedAt
		if x.DBSuccess != nil {
			asOf = *x.DBSuccess
		}
		acc := &struct {
			CustomerNo   *string   `json:"customer_no"`
			Name         string    `json:"name"`
			PhoneMasked  *string   `json:"phone_masked"`
			Address      *string   `json:"address"`
			CategoryName *string   `json:"category_name"`
			Suspended    bool      `json:"suspended"`
			DataAsOf     time.Time `json:"data_as_of"`
		}{CustomerNo: c.No, Name: c.Name, Address: addr, CategoryName: cat, Suspended: c.Suspended, DataAsOf: asOf.UTC()}
		if ph := firstNonNil(c.Mobile, c.WA); ph != nil {
			acc.PhoneMasked = strp(members.MaskPhone(*ph))
		}
		d.Accurate = acc
		switch {
		case c.phoneMatch(x.Phone):
			add("PHONE_MATCH", "PASS")
		case c.Mobile == nil && c.WA == nil:
			add("PHONE_MATCH", "WARN")
		default:
			add("PHONE_MATCH", "FAIL")
		}
		if sameName(c.Name, x.MemberName, x.CompanyName) {
			add("NAME_SIMILARITY", "PASS")
		} else {
			add("NAME_SIMILARITY", "WARN")
		}
		if c.Suspended {
			add("CUSTOMER_SUSPENDED", "WARN")
		} else {
			add("CUSTOMER_SUSPENDED", "PASS")
		}
	}
	add("CUSTOMER_ALREADY_CLAIMED", "PASS") // indeks SK-6: tidak ada mapping aktif lain untuk customer ini
	shared, _, err := sharedPhone(ctx, q, x.Phone)
	if err != nil {
		return nil, err
	}
	if shared {
		add("SHARED_PHONE", "WARN")
	} else {
		add("SHARED_PHONE", "PASS")
	}
	ex, err := excludedNow(ctx, q, x.DBID, x.CustID, dateOf(s.now()))
	if err != nil {
		return nil, err
	}
	if ex {
		add("CUSTOMER_EXCLUDED", "FAIL")
	} else {
		add("CUSTOMER_EXCLUDED", "PASS")
	}
	if stale {
		add("DATA_STALE", "WARN")
	} else {
		add("DATA_STALE", "PASS")
	}
	// Dampak jika disetujui hari ini.
	if x.Status == "PENDING_VERIFICATION" || x.Status == "WAITING_MEMBER_DOCUMENT" {
		pre, err := points.ClaimPreview(ctx, q, x.DBID, x.CustID, dateOf(s.now()))
		if err != nil {
			return nil, err
		}
		d.Impact = impact{DOs: len(pre.DOIDs), Points: pre.Points, Outside: pre.Outside}
		var th int64
		if err := admin.RequireSetting(ctx, q, "mapping.claim_approval_threshold_points", &th); err == nil {
			d.Impact.RequiresSecond = pre.Points > th
		}
	}
	if d.Blocking, err = s.blocking(ctx, q, x); err != nil {
		return nil, err
	}
	rows, err := q.Query(ctx, `SELECT id, submission_round, uploaded_at FROM mapping_evidence WHERE mapping_id = $1
		ORDER BY submission_round, id`, x.ID)
	if err != nil {
		return nil, err
	}
	d.Evidence, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (evidence, error) {
		var id int64
		var e evidence
		err := r.Scan(&id, &e.Round, &e.UploadedAt)
		e.ID, e.UploadedAt = s.evIDs.UUID(id), e.UploadedAt.UTC()
		return e, err
	})
	if err != nil {
		return nil, err
	}
	hrows, err := q.Query(ctx, `SELECT h.from_status, h.to_status, CASE h.actor_type WHEN 'ADMIN' THEN au.name
		  WHEN 'MEMBER' THEN mu.name END, h.note, h.created_at
		FROM mapping_history h LEFT JOIN admin_users au ON h.actor_type = 'ADMIN' AND au.id = h.actor_id
		LEFT JOIN member_users mu ON h.actor_type = 'MEMBER' AND mu.id = h.actor_id
		WHERE h.mapping_id = $1 ORDER BY h.created_at, h.id`, x.ID)
	if err != nil {
		return nil, err
	}
	d.History, err = pgx.CollectRows(hrows, func(r pgx.CollectableRow) (histEntry, error) {
		var h histEntry
		err := r.Scan(&h.From, &h.To, &h.Actor, &h.Note, &h.At)
		h.At = h.At.UTC()
		return h, err
	})
	if err != nil {
		return nil, err
	}
	if p := admin.PrincipalFrom(ctx); p != nil {
		pend, err := s.adm.PendingApprovals(ctx, q, p, entityMapping, []int64{x.ID})
		if err != nil {
			return nil, err
		}
		if v, ok := pend[x.ID]; ok {
			if list, ok := v.([]any); ok {
				d.PendingApprovals = list
			} else {
				d.PendingApprovals = append(d.PendingApprovals, v)
			}
		}
	}
	return d, nil
}

func firstNonNil(a, b *string) *string {
	if a != nil {
		return a
	}
	return b
}

// sameName: hanya untuk tanda informasi (PRD 8.1, EC-C1). Huruf besar-kecil dan spasi diabaikan.
func sameName(customer, member string, company *string) bool {
	norm := func(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), " ") }
	c := norm(customer)
	return c == norm(member) || (company != nil && c == norm(*company))
}

func (s *Service) handleAdminGet(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	x, err := s.mappingParam(ctx, s.pool, r, false)
	if err != nil {
		return err
	}
	d, err := s.detail(ctx, s.pool, x)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, d, nil)
	return nil
}

func hasPending(ctx context.Context, q db.Q, mappingID int64) (bool, error) {
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM approval_requests WHERE entity_type = $1 AND entity_id = $2
		AND status = 'PENDING')`, entityMapping, mappingID).Scan(&ok)
	return ok, err
}

// decidable: mapping bisa diputuskan admin (setujui/tolak/minta dokumen).
func (s *Service) decidable(ctx context.Context, q db.Q, x *row, statuses ...string) error {
	okStatus := false
	for _, st := range statuses {
		okStatus = okStatus || x.Status == st
	}
	if !okStatus {
		return httpx.ErrConflict("status mapping sudah berubah").With("reason", x.Status)
	}
	pend, err := hasPending(ctx, q, x.ID)
	if err != nil {
		return err
	}
	if pend {
		return httpx.E(409, "APPROVAL_ALREADY_PENDING", "ada pengajuan yang menunggu checker")
	}
	return nil
}

// handleApprove: RM-1. Di atas ambang klaim → pengajuan MAPPING_CLAIM_ABOVE_THRESHOLD; mapping tetap menunggu (I4-6).
func (s *Service) handleApprove(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Note *string `json:"note"`
	}
	if err := httpx.DecodeOptional(r, &in); err != nil {
		return err
	}
	f := httpx.Fields{}
	note := optNote(f, "note", in.Note, 500)
	if err := f.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	var out any
	status := 200
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		x, err := s.mappingParam(ctx, tx, r, true)
		if err != nil {
			return err
		}
		if err := s.decidable(ctx, tx, x, "PENDING_VERIFICATION"); err != nil {
			return err
		}
		bl, err := s.blocking(ctx, tx, x)
		if err != nil {
			return err
		}
		if len(bl) > 0 {
			return httpx.ErrConflict("mapping tidak bisa disetujui").With("reason", bl[0])
		}
		th, err := setting[int64](ctx, tx, "mapping.claim_approval_threshold_points")
		if err != nil {
			return err
		}
		pre, err := points.ClaimPreview(ctx, tx, x.DBID, x.CustID, dateOf(s.now()))
		if err != nil {
			return err
		}
		if pre.Points > th {
			a, _, err := s.adm.CreateApproval(ctx, tx, p, admin.ApprovalInput{ActionType: "MAPPING_CLAIM_ABOVE_THRESHOLD",
				Payload: map[string]any{"mapping_id": x.PublicID, "claimable_points": pre.Points,
					"claimable_delivery_orders": len(pre.DOIDs), "threshold_points": th},
				Summary:    "Hubungkan " + deref(x.CustomerNo) + " ke " + x.MemberName + " dengan klaim di atas ambang",
				EntityType: entityMapping, EntityID: &x.ID, DBID: &x.DBID, MakerNote: note,
				IdempotencyKey: r.Header.Get("Idempotency-Key")})
			if err != nil {
				return err
			}
			status = 202
			out, err = s.adm.ApprovalView(ctx, tx, p, a)
			return err
		}
		if err := s.link(ctx, tx, x, p.AdminID, note); err != nil {
			return err
		}
		fresh, err := s.mappingBy(ctx, tx, `m.id = $1`, false, x.ID)
		if err != nil {
			return err
		}
		out, err = s.detail(ctx, tx, fresh)
		return err
	})
	if err != nil {
		return err
	}
	httpx.Data(w, status, out, nil)
	return nil
}

func deref(s *string) string {
	if s == nil {
		return "customer"
	}
	return *s
}

// link: mapping LINKED oleh admin. match_method tetap cara pengajuan; verified_by_admin_id mencatat admin.
// Lalu akun VERIFIED dan klaim (afterLinked).
func (s *Service) link(ctx context.Context, tx pgx.Tx, x *row, adminID int64, note *string) error {
	now := s.now()
	if _, err := tx.Exec(ctx, `UPDATE membership_customer_mappings SET status = 'LINKED',
		linked_at = $2, verified_at = $2, verified_by_admin_id = $3, no_response = false WHERE id = $1`, x.ID, now, adminID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE memberships SET verified_by_admin_id = coalesce(verified_by_admin_id, $2) WHERE id = $1`,
		x.Membership, adminID); err != nil {
		return err
	}
	if err := history(ctx, tx, x.ID, strp(x.Status), "LINKED", "ADMIN", &adminID, note, now); err != nil {
		return err
	}
	if err := s.afterLinked(ctx, tx, x.ID, x.Membership, now); err != nil {
		return err
	}
	return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &adminID, Action: "customer_mapping.approve",
		EntityType: entityMapping, EntityID: x.PublicID.String(), DBID: &x.DBID,
		Before: map[string]any{"status": x.Status}, After: map[string]any{"status": "LINKED", "note": note}})
}

// handleReject: alasan dari daftar (RM-6). Member hanya melihat label alasan; catatan untuk internal.
func (s *Service) handleReject(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Code    string  `json:"reason_code"`
		Note    *string `json:"note"`
		Restock *bool   `json:"restock"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	f := httpx.Fields{}
	if in.Code == "" {
		f.Add("reason_code", "REQUIRED")
	}
	if in.Restock != nil {
		f.Add("restock", "NOT_ALLOWED") // hanya untuk penukaran
	}
	note := optNote(f, "note", in.Note, 500)
	if err := f.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	var out *detail
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var codeID int64
		var needsNote bool
		err := tx.QueryRow(ctx, `SELECT id, requires_note FROM reason_codes WHERE context = 'MAPPING_REJECTION' AND code = $1
			AND active`, in.Code).Scan(&codeID, &needsNote)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.Fields{"reason_code": "INVALID"}.Err()
		}
		if err != nil {
			return err
		}
		if needsNote && (note == nil || utf8.RuneCountInString(*note) < 5) {
			return httpx.Fields{"note": "REQUIRED"}.Err()
		}
		x, err := s.mappingParam(ctx, tx, r, true)
		if err != nil {
			return err
		}
		if err := s.decidable(ctx, tx, x, "PENDING_VERIFICATION", "WAITING_MEMBER_DOCUMENT"); err != nil {
			return err
		}
		now := s.now()
		if _, err := tx.Exec(ctx, `UPDATE membership_customer_mappings SET status = 'REJECTED', rejected_reason_code_id = $2,
			rejected_note = $3, verified_at = $4, verified_by_admin_id = $5 WHERE id = $1`, x.ID, codeID, note, now, p.AdminID); err != nil {
			return err
		}
		aid := p.AdminID
		if err := history(ctx, tx, x.ID, strp(x.Status), "REJECTED", "ADMIN", &aid, note, now); err != nil {
			return err
		}
		if err := settleAccountStatus(ctx, tx, x.Membership); err != nil {
			return err
		}
		if err := admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &aid, Action: "customer_mapping.reject",
			EntityType: entityMapping, EntityID: x.PublicID.String(), DBID: &x.DBID, Before: map[string]any{"status": x.Status},
			After: map[string]any{"status": "REJECTED", "reason_code": in.Code, "note": note}}); err != nil {
			return err
		}
		fresh, err := s.mappingBy(ctx, tx, `m.id = $1`, false, x.ID)
		if err != nil {
			return err
		}
		out, err = s.detail(ctx, tx, fresh)
		return err
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// handleRequestDocuments: RM-3. Batas dari mapping.document_due_days; lewat batas → kembali ke antrean (job).
func (s *Service) handleRequestDocuments(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Message string `json:"message"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	msg := strings.TrimSpace(in.Message)
	if n := utf8.RuneCountInString(msg); n < 5 || n > 500 {
		return httpx.Fields{"message": "LENGTH"}.Err()
	}
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	var out *detail
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		days, err := setting[int64](ctx, tx, "mapping.document_due_days")
		if err != nil {
			return err
		}
		x, err := s.mappingParam(ctx, tx, r, true)
		if err != nil {
			return err
		}
		if err := s.decidable(ctx, tx, x, "PENDING_VERIFICATION"); err != nil {
			return err
		}
		now := s.now()
		due := now.AddDate(0, 0, int(days))
		if _, err := tx.Exec(ctx, `UPDATE membership_customer_mappings SET status = 'WAITING_MEMBER_DOCUMENT',
			document_requested_at = $2, document_due_at = $3, document_request_note = $4, no_response = false WHERE id = $1`,
			x.ID, now, due, msg); err != nil {
			return err
		}
		aid := p.AdminID
		if err := history(ctx, tx, x.ID, strp(x.Status), "WAITING_MEMBER_DOCUMENT", "ADMIN", &aid, &msg, now); err != nil {
			return err
		}
		if err := admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &aid, Action: "customer_mapping.request_documents",
			EntityType: entityMapping, EntityID: x.PublicID.String(), DBID: &x.DBID, Before: map[string]any{"status": x.Status},
			After: map[string]any{"status": "WAITING_MEMBER_DOCUMENT", "due_at": due}}); err != nil {
			return err
		}
		fresh, err := s.mappingBy(ctx, tx, `m.id = $1`, false, x.ID)
		if err != nil {
			return err
		}
		out, err = s.detail(ctx, tx, fresh)
		return err
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// handleUnlink: selalu maker-checker (Phase 1 §8). Executor mencabut mapping lalu mapping.reassign RELEASE.
func (s *Service) handleUnlink(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Reason string `json:"reason"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	reason := strings.TrimSpace(in.Reason)
	if n := utf8.RuneCountInString(reason); n < 5 || n > 500 {
		return httpx.Fields{"reason": "LENGTH"}.Err()
	}
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	var out any
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		x, err := s.mappingParam(ctx, tx, r, true)
		if err != nil {
			return err
		}
		if x.Status != "LINKED" && x.Status != "SUSPENDED" {
			return httpx.ErrConflict("mapping tidak terhubung").With("reason", x.Status)
		}
		a, _, err := s.adm.CreateApproval(ctx, tx, p, admin.ApprovalInput{ActionType: "UNMAPPING",
			Payload: map[string]any{"mapping_id": x.PublicID, "reason": reason},
			Summary: "Lepas " + deref(x.CustomerNo) + " dari " + x.MemberName, EntityType: entityMapping, EntityID: &x.ID,
			DBID: &x.DBID, MakerNote: &reason, IdempotencyKey: r.Header.Get("Idempotency-Key")})
		if err != nil {
			return err
		}
		out, err = s.adm.ApprovalView(ctx, tx, p, a)
		return err
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 202, out, nil)
	return nil
}

// handleEvidenceURL: URL lihat berumur pendek; setiap akses tercatat di audit log.
func (s *Service) handleEvidenceURL(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	pub, err := uuid.Parse(chi.URLParam(r, "evidence_id"))
	if err != nil {
		return httpx.ErrNotFound()
	}
	id, err := s.evIDs.FromUUID(pub)
	if err != nil {
		return httpx.ErrNotFound()
	}
	var key, ct string
	var mappingID int64
	err = s.pool.QueryRow(ctx, `SELECT object_key, content_type, mapping_id FROM mapping_evidence WHERE id = $1`, id).
		Scan(&key, &ct, &mappingID)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.ErrNotFound()
	}
	if err != nil {
		return err
	}
	x, err := s.mappingBy(ctx, s.pool, `m.id = $1`, false, mappingID)
	if err != nil {
		return err
	}
	if s.store == nil {
		return errNoStore
	}
	p := admin.PrincipalFrom(ctx)
	u, exp := s.store.SignGet(key, ct, s.cfg.BlobURLTTL)
	aid := p.AdminID
	if err := admin.Audit(ctx, s.pool, admin.AuditEntry{ActorType: "ADMIN", ActorID: &aid, Action: "mapping_evidence.view",
		EntityType: entityMapping, EntityID: x.PublicID.String(), DBID: &x.DBID, After: map[string]any{"evidence_id": pub}}); err != nil {
		return err
	}
	httpx.Data(w, 200, map[string]any{"url": u, "expires_at": exp}, nil)
	return nil
}

// settleAccountStatus: akun "Menunggu verifikasi" kembali "Terdaftar" bila tidak ada lagi pengajuan yang berjalan
// dan belum ada akun pelanggan yang terhubung (dokumen 49 AU-2, disetujui 3 Des 2026). Akun yang sudah terverifikasi
// tidak berubah.
func settleAccountStatus(ctx context.Context, tx pgx.Tx, membershipID int64) error {
	_, err := tx.Exec(ctx, `UPDATE member_users SET account_status = 'REGISTERED'
		WHERE id = (SELECT member_user_id FROM memberships WHERE id = $1) AND account_status = 'PENDING_VERIFICATION'
		  AND NOT EXISTS (SELECT 1 FROM membership_customer_mappings WHERE membership_id = $1
		    AND status IN ('PENDING_VERIFICATION', 'WAITING_MEMBER_DOCUMENT', 'LINKED', 'SUSPENDED'))`, membershipID)
	return err
}
