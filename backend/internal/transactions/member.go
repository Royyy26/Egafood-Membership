package transactions

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/members"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/points"
)

// Endpoint member I-6a (dokumen 41 §1): riwayat poin (M-14), jaringan distributor–agen, daftar dan detail transaksi
// (M-12, M-13). ID transaksi = ID publik accrual. Status member diturunkan dari state accrual (dokumen 19 §2.1);
// accrual yang belum/tidak pernah diklaim tidak tampil.

const memberStatusSQL = `CASE a.state WHEN 'ADJUSTED' THEN 'CORRECTED' WHEN 'REVERSED' THEN 'CANCELLED' ELSE a.state END`

var memberStatuses = map[string]bool{"PENDING": true, "ON_HOLD": true, "AVAILABLE": true, "CORRECTED": true, "CANCELLED": true}

// MemberMount memasang endpoint member. auth = middleware autentikasi member (members.Service.Authenticate).
func (s *Service) MemberMount(auth func(http.Handler) http.Handler) func(chi.Router) {
	return func(r chi.Router) {
		w := httpx.Wrap
		r.Group(func(r chi.Router) {
			r.Use(auth)
			r.Get("/membership/history", w(s.handleMemberHistory))
			r.Get("/membership/network", w(s.handleMemberNetwork))
			r.Get("/transactions", w(s.handleMemberList))
			r.Get("/transactions/points", w(s.handleMemberPoints))
			r.Get("/transactions/{transaction_id}", w(s.handleMemberDetail))
		})
	}
}

func (s *Service) pageArgs(r *http.Request) (int, int, error) {
	limit, err := httpx.IntQuery(r, "limit", 20, 1, 100)
	if err != nil {
		return 0, 0, err
	}
	off := 0
	if c := r.URL.Query().Get("cursor"); c != "" {
		v, err := s.cursors.Decode(c)
		if err != nil || v < 0 {
			return 0, 0, httpx.Fields{"cursor": "INVALID"}.Err()
		}
		off = int(v)
	}
	return off, limit, nil
}

func (s *Service) pageMeta(off, limit int, more bool) map[string]any {
	var next *string
	if more {
		c := s.cursors.Encode(int64(off + limit))
		next = &c
	}
	return map[string]any{"next_cursor": next}
}

// ---- riwayat poin (M-14) ----

type txRef struct {
	ID       uuid.UUID        `json:"id"`
	DONumber string           `json:"do_number"`
	Company  admin.CompanyRef `json:"company"`
}

type redemptionRef struct {
	ID     uuid.UUID `json:"id"`
	Number string    `json:"redemption_number"`
}

type memberLedgerEntry struct {
	ID           uuid.UUID      `json:"id"`
	EntryType    string         `json:"entry_type"`
	Bucket       string         `json:"bucket"`
	Points       int64          `json:"points"`
	BalanceAfter int64          `json:"balance_after"`
	CreatedAt    time.Time      `json:"created_at"`
	Transaction  *txRef         `json:"transaction"`
	Redemption   *redemptionRef `json:"redemption"`
	RelatedDocNo *string        `json:"related_document_no"`
}

// Entri ledger milik member. Adjustment manual tanpa accrual tetap ditautkan ke accrual DO-nya (bila ada) agar
// bisa dibuka di M-13; accrual yang tidak lagi milik member tidak ditautkan.
const memberLedgerSQL = `SELECT l.ledger_uid, l.entry_type, l.bucket, l.points, l.bucket_balance_after, l.created_at,
	  a.public_id, d.do_number, db.public_id, db.alias, r.public_id, r.redemption_number, l.related_document_no
	FROM point_ledger l
	LEFT JOIN point_accruals a ON a.id = COALESCE(l.point_accrual_id,
	  (SELECT x.id FROM point_accruals x WHERE x.delivery_order_id = l.delivery_order_id
	     AND x.membership_id = l.membership_id ORDER BY x.id DESC LIMIT 1)) AND a.membership_id = l.membership_id
	LEFT JOIN delivery_orders d ON d.id = a.delivery_order_id
	LEFT JOIN accurate_databases db ON db.id = a.accurate_database_id
	LEFT JOIN redemptions r ON r.id = l.redemption_id`

func scanLedger(rows pgx.Rows) ([]memberLedgerEntry, error) {
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (memberLedgerEntry, error) {
		var e memberLedgerEntry
		var aid, dbid, rid *uuid.UUID
		var doNo, alias, rno *string
		if err := r.Scan(&e.ID, &e.EntryType, &e.Bucket, &e.Points, &e.BalanceAfter, &e.CreatedAt, &aid, &doNo, &dbid,
			&alias, &rid, &rno, &e.RelatedDocNo); err != nil {
			return e, err
		}
		if aid != nil {
			e.Transaction = &txRef{ID: *aid, DONumber: deref(doNo), Company: admin.CompanyRef{DatabaseID: *dbid, Name: deref(alias)}}
		}
		if rid != nil {
			e.Redemption = &redemptionRef{ID: *rid, Number: deref(rno)}
		}
		return e, nil
	})
	if out == nil {
		out = []memberLedgerEntry{}
	}
	return out, err
}

func (s *Service) handleMemberHistory(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	off, limit, err := s.pageArgs(r)
	if err != nil {
		return err
	}
	bucket, err := enumQuery(r, "bucket", map[string]bool{"PENDING": true, "AVAILABLE": true})
	if err != nil {
		return err
	}
	rows, err := s.pool.Query(ctx, memberLedgerSQL+` WHERE l.membership_id = $1 AND ($2::text IS NULL OR l.bucket = $2)
		ORDER BY l.id DESC OFFSET $3 LIMIT $4`, m.MembershipID, bucket, off, limit+1)
	if err != nil {
		return err
	}
	list, err := scanLedger(rows)
	if err != nil {
		return err
	}
	more := len(list) > limit
	if more {
		list = list[:limit]
	}
	httpx.Data(w, 200, list, s.pageMeta(off, limit, more))
	return nil
}

// ---- jaringan distributor–agen (hanya lihat) ----

type networkPeer struct {
	Name  string `json:"name"`
	Since string `json:"since"`
}

func (s *Service) handleMemberNetwork(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	out := struct {
		Distributor *networkPeer  `json:"distributor"`
		Agents      []networkPeer `json:"agents"`
	}{Agents: []networkPeer{}}
	// Nama: nama usaha bila diisi, selain itu nama member; distributor di luar sistem memakai teks dari member.
	const peerName = `COALESCE(NULLIF(ms.company_name, ''), mu.name)`
	var d networkPeer
	err := s.pool.QueryRow(ctx, `SELECT COALESCE(`+peerName+`, r.distributor_name_text, ''), to_char(r.effective_from, 'YYYY-MM-DD')
		FROM distributor_agent_relations r
		LEFT JOIN memberships ms ON ms.id = r.distributor_membership_id
		LEFT JOIN member_users mu ON mu.id = ms.member_user_id
		WHERE r.agent_membership_id = $1 AND r.effective_to IS NULL`, m.MembershipID).Scan(&d.Name, &d.Since)
	switch {
	case err == nil:
		out.Distributor = &d
	case !errors.Is(err, pgx.ErrNoRows):
		return err
	}
	rows, err := s.pool.Query(ctx, `SELECT `+peerName+`, to_char(r.effective_from, 'YYYY-MM-DD')
		FROM distributor_agent_relations r
		JOIN memberships ms ON ms.id = r.agent_membership_id
		JOIN member_users mu ON mu.id = ms.member_user_id
		WHERE r.distributor_membership_id = $1 AND r.effective_to IS NULL
		ORDER BY r.effective_from, r.id`, m.MembershipID)
	if err != nil {
		return err
	}
	agents, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (networkPeer, error) {
		var p networkPeer
		return p, r.Scan(&p.Name, &p.Since)
	})
	if err != nil {
		return err
	}
	if agents != nil {
		out.Agents = agents
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// ---- daftar transaksi (M-12) ----

type memberTx struct {
	ID             uuid.UUID        `json:"id"`
	DONumber       string           `json:"do_number"`
	TransDate      string           `json:"trans_date"`
	Company        admin.CompanyRef `json:"company"`
	Status         string           `json:"status"`
	Points         int64            `json:"points"`
	OriginalPoints *int64           `json:"original_points"`
}

// Poin awal = poin yang pertama kali diperoleh dari DO ini; hanya diisi bila dikoreksi atau dibatalkan.
const memberTxCols = `a.public_id, d.do_number, to_char(d.trans_date, 'YYYY-MM-DD'), db.public_id, db.alias, ` + memberStatusSQL + `,
	a.target_points, (SELECT sum(l.points) FROM point_ledger l WHERE l.point_accrual_id = a.id
	  AND l.membership_id = a.membership_id AND l.entry_type = 'EARNING')::bigint`

const memberTxFrom = ` FROM point_accruals a
	JOIN delivery_orders d ON d.id = a.delivery_order_id
	JOIN accurate_databases db ON db.id = a.accurate_database_id`

func scanMemberTx(row pgx.Row) (*memberTx, error) {
	t := &memberTx{}
	var orig *int64
	if err := row.Scan(&t.ID, &t.DONumber, &t.TransDate, &t.Company.DatabaseID, &t.Company.Name, &t.Status, &t.Points,
		&orig); err != nil {
		return nil, err
	}
	if (t.Status == "CORRECTED" || t.Status == "CANCELLED") && orig != nil && *orig != t.Points {
		t.OriginalPoints = orig
	}
	return t, nil
}

type memberFilter struct {
	status   *string
	database *uuid.UUID
	from, to *string
}

func memberFilterOf(r *http.Request, withStatus bool) (*memberFilter, error) {
	f := &memberFilter{}
	var err error
	if withStatus {
		if f.status, err = enumQuery(r, "status", memberStatuses); err != nil {
			return nil, err
		}
	}
	if v := r.URL.Query().Get("database_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			return nil, httpx.Fields{"database_id": "INVALID_FORMAT"}.Err()
		}
		f.database = &id
	}
	if f.from, err = dateQuery(r, "from"); err != nil {
		return nil, err
	}
	if f.to, err = dateQuery(r, "to"); err != nil {
		return nil, err
	}
	return f, nil
}

// where: kondisi dengan argumen mulai $1 = membership.
func (f *memberFilter) where(mid int64) (string, []any) {
	conds := []string{`a.membership_id = $1`, `a.state NOT IN ('UNCLAIMED', 'EXPIRED_UNCLAIMED')`}
	args := []any{mid}
	add := func(c string, v any) {
		args = append(args, v)
		conds = append(conds, strings.ReplaceAll(c, "$?", "$"+strconv.Itoa(len(args))))
	}
	if f.status != nil {
		add(memberStatusSQL+` = $?`, *f.status)
	}
	if f.database != nil {
		add(`db.public_id = $?`, *f.database)
	}
	if f.from != nil {
		add(`d.trans_date >= $?::date`, *f.from)
	}
	if f.to != nil {
		add(`d.trans_date <= $?::date`, *f.to)
	}
	return strings.Join(conds, " AND "), args
}

func (s *Service) handleMemberList(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	off, limit, err := s.pageArgs(r)
	if err != nil {
		return err
	}
	f, err := memberFilterOf(r, true)
	if err != nil {
		return err
	}
	where, args := f.where(m.MembershipID)
	n := len(args)
	rows, err := s.pool.Query(ctx, `SELECT `+memberTxCols+memberTxFrom+` WHERE `+where+`
		ORDER BY d.trans_date DESC, a.id DESC OFFSET $`+strconv.Itoa(n+1)+` LIMIT $`+strconv.Itoa(n+2),
		append(args, off, limit+1)...)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (memberTx, error) {
		t, err := scanMemberTx(r)
		if err != nil {
			return memberTx{}, err
		}
		return *t, nil
	})
	if err != nil {
		return err
	}
	if list == nil {
		list = []memberTx{}
	}
	more := len(list) > limit
	if more {
		list = list[:limit]
	}
	httpx.Data(w, 200, list, s.pageMeta(off, limit, more))
	return nil
}

// handleMemberPoints: jumlah transaksi dan poin per status dalam filter. Status tanpa transaksi tidak muncul.
func (s *Service) handleMemberPoints(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	f, err := memberFilterOf(r, false)
	if err != nil {
		return err
	}
	where, args := f.where(m.MembershipID)
	rows, err := s.pool.Query(ctx, `SELECT `+memberStatusSQL+` AS st, count(*), COALESCE(sum(a.target_points), 0)::bigint`+
		memberTxFrom+` WHERE `+where+` GROUP BY st ORDER BY st`, args...)
	if err != nil {
		return err
	}
	type row struct {
		Status       string `json:"status"`
		Transactions int64  `json:"transactions"`
		Points       int64  `json:"points"`
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		return x, r.Scan(&x.Status, &x.Transactions, &x.Points)
	})
	if err != nil {
		return err
	}
	if out == nil {
		out = []row{}
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// ---- detail transaksi (M-13) ----

type memberLine struct {
	ItemName       string  `json:"item_name"`
	Quantity       string  `json:"quantity"`
	UnitName       *string `json:"unit_name"`
	EligibleAmount string  `json:"eligible_amount"`
}

type timelineStep struct {
	Step string     `json:"step"`
	Done bool       `json:"done"`
	At   *time.Time `json:"at"`
}

type correction struct {
	Reason     string  `json:"reason"`
	DocumentNo *string `json:"document_no"`
}

type memberTxDetail struct {
	*memberTx
	Lines        []memberLine        `json:"lines"`
	Calculation  *calculation        `json:"calculation"`
	Timeline     []timelineStep      `json:"timeline"`
	Correction   *correction         `json:"correction"`
	HoldReason   *string             `json:"hold_reason"`
	PointHistory []memberLedgerEntry `json:"point_history"`
}

func (s *Service) handleMemberDetail(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	pub, err := uuid.Parse(chi.URLParam(r, "transaction_id"))
	if err != nil {
		return httpx.ErrNotFound()
	}
	v, err := s.memberDetail(ctx, s.pool, m.MembershipID, pub)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, v, nil)
	return nil
}

func (s *Service) memberDetail(ctx context.Context, q db.Q, mid int64, pub uuid.UUID) (*memberTxDetail, error) {
	var accID, doID int64
	var state, basis string
	var hold *string
	var activatedAt, validatedAt *time.Time
	var evRaw []byte
	var inclusive *bool
	row := q.QueryRow(ctx, `SELECT `+memberTxCols+`, a.id, d.id, a.state, a.hold_reason, p.activation_basis, a.activated_at,
		  a.manually_validated_at, d.last_evaluation, d.inclusive_tax`+memberTxFrom+`
		JOIN loyalty_programs p ON p.id = a.program_id
		WHERE a.public_id = $1 AND a.membership_id = $2 AND a.state NOT IN ('UNCLAIMED', 'EXPIRED_UNCLAIMED')`, pub, mid)
	t := &memberTx{}
	var orig *int64
	err := row.Scan(&t.ID, &t.DONumber, &t.TransDate, &t.Company.DatabaseID, &t.Company.Name, &t.Status, &t.Points, &orig,
		&accID, &doID, &state, &hold, &basis, &activatedAt, &validatedAt, &evRaw, &inclusive)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, httpx.ErrNotFound()
	}
	if err != nil {
		return nil, err
	}
	if (t.Status == "CORRECTED" || t.Status == "CANCELLED") && orig != nil && *orig != t.Points {
		t.OriginalPoints = orig
	}
	v := &memberTxDetail{memberTx: t, Lines: []memberLine{}, HoldReason: hold}
	all, err := s.lines(ctx, q, doID)
	if err != nil {
		return nil, err
	}
	for _, l := range all {
		if l.IsEligible {
			v.Lines = append(v.Lines, memberLine{ItemName: l.ItemName, Quantity: l.Quantity, UnitName: l.UnitName,
				EligibleAmount: l.EligibleAmount})
		}
	}
	var ev *points.Evaluation
	if len(evRaw) > 0 {
		ev = &points.Evaluation{}
		if err := json.Unmarshal(evRaw, ev); err != nil {
			return nil, err
		}
		v.Calculation = calcOf(ev, all, inclusive)
	}
	if v.Calculation == nil {
		// Kontrak mewajibkan blok perhitungan; tanpa evaluasi bernilai, angkanya diambil dari accrual.
		v.Calculation = &calculation{GrossAmount: "0.00", LineDiscountAmount: "0.00", HeaderDiscAlloc: "0.00",
			EligibleBefore: "0.00", EligibleAmount: "0.00", Percentage: "0", TargetPoints: t.Points, Rounding: "FLOOR_PER_DO"}
	}
	if v.Timeline, err = s.timeline(ctx, q, doID, t.TransDate, basis, state, activatedAt, validatedAt); err != nil {
		return nil, err
	}
	rows, err := q.Query(ctx, memberLedgerSQL+` WHERE l.membership_id = $1 AND (l.point_accrual_id = $2
		OR (l.point_accrual_id IS NULL AND l.delivery_order_id = $3)) ORDER BY l.id`, mid, accID, doID)
	if err != nil {
		return nil, err
	}
	if v.PointHistory, err = scanLedger(rows); err != nil {
		return nil, err
	}
	v.Correction = correctionOf(state, ev, v.PointHistory)
	return v, nil
}

// correctionOf: alasan koreksi untuk layar. Dibatalkan = DO dibatalkan; dikoreksi = retur (dengan nomor terakhir),
// adjustment manual, atau revisi DO.
func correctionOf(state string, ev *points.Evaluation, hist []memberLedgerEntry) *correction {
	switch state {
	case "REVERSED":
		return &correction{Reason: "DO_CANCELLED"}
	case "ADJUSTED":
	default:
		return nil
	}
	if ev != nil && len(ev.Returns) > 0 {
		no := ev.Returns[len(ev.Returns)-1]
		return &correction{Reason: "RETURN", DocumentNo: &no}
	}
	for i := len(hist) - 1; i >= 0; i-- {
		if hist[i].RelatedDocNo != nil {
			return &correction{Reason: "RETURN", DocumentNo: hist[i].RelatedDocNo}
		}
	}
	return &correction{Reason: "DO_REVISED"}
}

// timeline: langkah menuju "siap ditukar" menurut dasar aktivasi program (OBD-04). Tanggal dokumen Accurate
// (DO, faktur, pelunasan) dikirim sebagai tengah malam UTC; aplikasi hanya menampilkan tanggalnya.
func (s *Service) timeline(ctx context.Context, q db.Q, doID int64, doDate, basis, state string,
	activatedAt, validatedAt *time.Time) ([]timelineStep, error) {
	day := func(v *string) *time.Time {
		if v == nil {
			return nil
		}
		t, err := time.Parse(time.DateOnly, *v)
		if err != nil {
			return nil
		}
		return &t
	}
	out := []timelineStep{{Step: "DO_RECEIVED", Done: true, At: day(&doDate)}}
	if basis == "INVOICE_ISSUED" || basis == "INVOICE_PAID" {
		var n, paid int
		var first, lastPaid *string
		if err := q.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE i.is_paid IS TRUE),
			  to_char(min(i.trans_date), 'YYYY-MM-DD'), to_char(max(i.last_payment_date), 'YYYY-MM-DD')
			FROM sales_invoices i WHERE NOT i.deleted_in_source AND EXISTS (SELECT 1 FROM sales_invoice_lines l
			  WHERE l.sales_invoice_id = i.id AND l.delivery_order_id = $1)`, doID).Scan(&n, &paid, &first, &lastPaid); err != nil {
			return nil, err
		}
		inv := timelineStep{Step: "INVOICE_ISSUED", Done: n > 0}
		if inv.Done {
			inv.At = day(first)
		}
		out = append(out, inv)
		if basis == "INVOICE_PAID" {
			p := timelineStep{Step: "INVOICE_PAID", Done: n > 0 && paid == n}
			if p.Done {
				p.At = day(lastPaid)
			}
			out = append(out, p)
		}
	}
	if basis == "MANUAL" {
		out = append(out, timelineStep{Step: "ADMIN_VALIDATED", Done: validatedAt != nil, At: validatedAt})
	}
	avail := timelineStep{Step: "POINTS_AVAILABLE", Done: activatedAt != nil && (state == "AVAILABLE" || state == "ADJUSTED")}
	if avail.Done {
		avail.At = activatedAt
	}
	return append(out, avail), nil
}
