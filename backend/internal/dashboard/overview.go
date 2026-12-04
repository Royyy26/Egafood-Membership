package dashboard

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/integration"
	"egafood-membership/backend/internal/mapping"
	"egafood-membership/backend/internal/membercat"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/rewards"
	"egafood-membership/backend/internal/transactions"
)

type overview struct {
	Scope struct {
		Consolidated bool              `json:"consolidated"`
		Company      *admin.CompanyRef `json:"company"`
	} `json:"scope"`
	Period struct {
		From string `json:"from"`
		To   string `json:"to"`
	} `json:"period"`
	DataAsOf time.Time `json:"data_as_of"`
	Members  struct {
		Total               int            `json:"total"`
		ByCategory          map[string]int `json:"by_category"`
		Active30d           int            `json:"active_30d"`
		PendingVerification int            `json:"pending_verification"`
	} `json:"members"`
	Transactions struct {
		DeliveryOrders          int    `json:"delivery_orders"`
		CountedAmount           string `json:"counted_amount"`
		UnclaimedDeliveryOrders int    `json:"unclaimed_delivery_orders"`
	} `json:"transactions"`
	Points struct {
		Issued      int64  `json:"issued"`
		Redeemed    *int64 `json:"redeemed"`
		Outstanding *int64 `json:"outstanding"`
		Pending     int64  `json:"pending"`
	} `json:"points"`
	Redemptions struct {
		Count int `json:"count"`
	} `json:"redemptions"`
	Databases struct {
		Active  int `json:"active"`
		Total   int `json:"total"`
		Problem int `json:"problem"`
	} `json:"databases"`
	PerCompany []*companyRow `json:"per_company,omitempty"`
	Todo       []todoItem    `json:"todo"`
}

type companyRow struct {
	dbID           int64
	Company        admin.CompanyRef `json:"company"`
	DeliveryOrders int              `json:"delivery_orders"`
	CountedAmount  string           `json:"counted_amount"`
	PointsIssued   int64            `json:"points_issued"`
	PointsPending  int64            `json:"points_pending"`
	SyncState      string           `json:"sync_state"`
	DataAsOf       *time.Time       `json:"data_as_of"`
}

type todoItem struct {
	Kind       string     `json:"kind"`
	Count      int        `json:"count"`
	OldestAt   *time.Time `json:"oldest_at"`
	Actionable bool       `json:"actionable"`
}

// Syarat DO dihitung (RO-2): customer terhubung ke member, nilai dihitung > 0, tidak dihapus di Accurate, tidak sedang
// ditinjau/diabaikan. $1 = scope.
const countedDO = `
	NOT d.deleted_in_source AND d.processing_status = 'OK' AND d.total_eligible_amount > 0
	AND ($1::bigint[] IS NULL OR d.accurate_database_id = ANY($1))
	AND EXISTS (SELECT 1 FROM point_accruals a WHERE a.delivery_order_id = d.id AND a.membership_id IS NOT NULL
	            AND a.state <> 'REVERSED')`

// notRefunded: penukaran yang poinnya tidak dikembalikan (ditolak/batal setelah disetujui).
const notRefunded = `NOT EXISTS (SELECT 1 FROM point_ledger x WHERE x.redemption_id = r.id AND x.entry_type = 'REDEMPTION_REVERSAL')`

func (s *Service) handleOverview(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	sc, err := s.scopeOf(ctx, r)
	if err != nil {
		return err
	}
	now := s.now()
	today := day(now)
	from, to, err := period(r, today)
	if err != nil {
		return err
	}
	o := &overview{}
	o.Scope.Consolidated = sc.db == nil
	o.Scope.Company = sc.company
	o.Period.From, o.Period.To = from.Format(dateFmt), to.Format(dateFmt)
	fromTS, toTS := from, to.AddDate(0, 0, 1) // timestamp: [from, to+1)
	ids := sc.ids
	q := s.pool

	// Member. Konsolidasi tanpa data scope = semua akun terdaftar; selain itu member yang terhubung ke database dalam cakupan.
	cats, err := membercat.AllCodes(ctx, q)
	if err != nil {
		return err
	}
	o.Members.ByCategory = map[string]int{}
	for _, c := range cats {
		o.Members.ByCategory[c] = 0
	}
	rows, err := q.Query(ctx, `SELECT ms.category, count(*) FROM memberships ms JOIN member_users u ON u.id = ms.member_user_id
		WHERE u.deactivated_at IS NULL AND ($1::bigint[] IS NULL OR EXISTS (SELECT 1 FROM membership_customer_mappings mm
		  WHERE mm.membership_id = ms.id AND mm.status = 'LINKED' AND mm.accurate_database_id = ANY($1)))
		GROUP BY 1`, ids)
	if err != nil {
		return err
	}
	for rows.Next() {
		var c string
		var n int
		if err := rows.Scan(&c, &n); err != nil {
			rows.Close()
			return err
		}
		o.Members.ByCategory[c] = n
		o.Members.Total += n
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if sc.all() {
		err = q.QueryRow(ctx, `SELECT count(*) FROM member_users WHERE account_status = 'PENDING_VERIFICATION'
			AND deactivated_at IS NULL`).Scan(&o.Members.PendingVerification)
	} else {
		err = q.QueryRow(ctx, `SELECT count(DISTINCT membership_id) FROM membership_customer_mappings
			WHERE status = 'PENDING_VERIFICATION' AND accurate_database_id = ANY($1)`, ids).Scan(&o.Members.PendingVerification)
	}
	if err != nil {
		return err
	}
	// Member aktif: selalu 30 hari terakhir (G-29), tidak ikut pemilih periode.
	if err := q.QueryRow(ctx, `SELECT count(DISTINCT a.membership_id) FROM point_accruals a
		JOIN delivery_orders d ON d.id = a.delivery_order_id
		WHERE a.membership_id IS NOT NULL AND a.state <> 'REVERSED' AND a.target_points > 0
		  AND NOT d.deleted_in_source AND d.processing_status = 'OK'
		  AND d.trans_date BETWEEN $2::date AND $3::date
		  AND ($1::bigint[] IS NULL OR a.accurate_database_id = ANY($1))`,
		ids, today.AddDate(0, 0, -29).Format(dateFmt), today.Format(dateFmt)).Scan(&o.Members.Active30d); err != nil {
		return err
	}

	// Transaksi dan poin dalam periode, sekaligus per perusahaan.
	per := map[int64]*companyRow{}
	row := func(id int64) *companyRow {
		if per[id] == nil {
			per[id] = &companyRow{dbID: id, CountedAmount: "0.00"}
		}
		return per[id]
	}
	rows, err = q.Query(ctx, `SELECT d.accurate_database_id, count(*), sum(d.total_eligible_amount)::numeric(18,2)::text
		FROM delivery_orders d WHERE `+countedDO+` AND d.trans_date BETWEEN $2::date AND $3::date GROUP BY 1`,
		ids, o.Period.From, o.Period.To)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id int64
		x := &companyRow{}
		if err := rows.Scan(&id, &x.DeliveryOrders, &x.CountedAmount); err != nil {
			rows.Close()
			return err
		}
		c := row(id)
		c.DeliveryOrders, c.CountedAmount = x.DeliveryOrders, x.CountedAmount
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	rows, err = q.Query(ctx, `SELECT l.accurate_database_id, sum(l.points)::bigint FROM point_ledger l
		JOIN delivery_orders d ON d.id = l.delivery_order_id
		WHERE l.entry_type = 'EARNING' AND d.trans_date BETWEEN $2::date AND $3::date
		  AND ($1::bigint[] IS NULL OR l.accurate_database_id = ANY($1)) GROUP BY 1`, ids, o.Period.From, o.Period.To)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id, n int64
		if err := rows.Scan(&id, &n); err != nil {
			rows.Close()
			return err
		}
		row(id).PointsIssued = n
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	// Poin tertunda: sama dengan kolom A-02 (accrual PENDING dan ON_HOLD).
	rows, err = q.Query(ctx, `SELECT accurate_database_id, sum(target_points)::bigint FROM point_accruals
		WHERE state IN ('PENDING', 'ON_HOLD') AND ($1::bigint[] IS NULL OR accurate_database_id = ANY($1)) GROUP BY 1`, ids)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id, n int64
		if err := rows.Scan(&id, &n); err != nil {
			rows.Close()
			return err
		}
		row(id).PointsPending = n
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if err := q.QueryRow(ctx, `SELECT count(*), COALESCE(sum(d.total_eligible_amount), 0)::numeric(18,2)::text
		FROM delivery_orders d WHERE `+countedDO+` AND d.trans_date BETWEEN $2::date AND $3::date`,
		ids, o.Period.From, o.Period.To).Scan(&o.Transactions.DeliveryOrders, &o.Transactions.CountedAmount); err != nil {
		return err
	}
	for _, c := range per {
		o.Points.Issued += c.PointsIssued
		o.Points.Pending += c.PointsPending
	}
	// DO belum diklaim: customer belum terhubung dan masih dalam masa klaim (OBD-06); sama dengan A-14 tanpa yang ditinjau.
	if err := q.QueryRow(ctx, `SELECT count(DISTINCT d.id) FROM point_accruals a JOIN delivery_orders d ON d.id = a.delivery_order_id
		WHERE a.state = 'UNCLAIMED' AND a.membership_id IS NULL AND d.processing_status = 'OK' AND NOT d.deleted_in_source
		  AND a.claim_deadline >= $2::date AND ($1::bigint[] IS NULL OR a.accurate_database_id = ANY($1))`,
		ids, today.Format(dateFmt)).Scan(&o.Transactions.UnclaimedDeliveryOrders); err != nil {
		return err
	}

	// Ditukar dan beredar. Dalam cakupan terbatas dihitung menurut asal poin (lot, RO-3/TD-09).
	var redeemed, outstanding int64
	if sc.all() {
		err = q.QueryRow(ctx, `SELECT COALESCE(sum(r.points_used), 0)::bigint FROM redemptions r
			WHERE r.approved_at >= $1 AND r.approved_at < $2 AND `+notRefunded, fromTS, toTS).Scan(&redeemed)
		if err == nil {
			err = q.QueryRow(ctx, `SELECT COALESCE(sum(available), 0)::bigint FROM point_balances WHERE point_type = 'REWARD'`).Scan(&outstanding)
		}
	} else {
		err = q.QueryRow(ctx, `SELECT COALESCE(sum(c.points), 0)::bigint FROM redemptions r
			JOIN point_ledger l ON l.redemption_id = r.id AND l.entry_type = 'REDEMPTION'
			JOIN point_lot_consumptions c ON c.ledger_id = l.id JOIN point_lots lt ON lt.id = c.lot_id
			WHERE r.approved_at >= $2 AND r.approved_at < $3 AND `+notRefunded+` AND lt.accurate_database_id = ANY($1)`,
			ids, fromTS, toTS).Scan(&redeemed)
		if err == nil {
			err = q.QueryRow(ctx, `SELECT COALESCE(sum(remaining_points), 0)::bigint FROM point_lots
				WHERE accurate_database_id = ANY($1) AND remaining_points > 0 AND (expires_at IS NULL OR expires_at > $2)`,
				ids, now).Scan(&outstanding)
		}
	}
	if err != nil {
		return err
	}
	o.Points.Redeemed, o.Points.Outstanding = &redeemed, &outstanding
	// Redemption: semua status, tanpa data scope (satu penukaran bisa memakai poin beberapa perusahaan).
	if err := q.QueryRow(ctx, `SELECT count(*) FROM redemptions WHERE requested_at >= $1 AND requested_at < $2`,
		fromTS, toTS).Scan(&o.Redemptions.Count); err != nil {
		return err
	}

	// Database dalam cakupan.
	dbs, err := s.databases(ctx, ids)
	if err != nil {
		return err
	}
	var oldest *time.Time
	for _, d := range dbs {
		o.Databases.Total++
		if d.active {
			o.Databases.Active++
			if d.problem {
				o.Databases.Problem++
			}
			if d.lastSuccess != nil && (oldest == nil || d.lastSuccess.Before(*oldest)) {
				oldest = d.lastSuccess
			}
		}
		if sc.db == nil {
			c := row(d.id)
			c.Company = admin.CompanyRef{DatabaseID: d.pub, Name: d.alias}
			c.SyncState, c.DataAsOf = d.state, d.lastSuccess
			o.PerCompany = append(o.PerCompany, c)
		}
	}
	if sc.db == nil && o.PerCompany == nil {
		o.PerCompany = []*companyRow{}
	}
	o.DataAsOf = now
	if oldest != nil {
		o.DataAsOf = *oldest
	}

	if o.Todo, err = s.todo(ctx, sc); err != nil {
		return err
	}
	httpx.Data(w, 200, o, nil)
	return nil
}

type dbState struct {
	id              int64
	pub             uuid.UUID
	alias           string
	state           string
	active, problem bool
	lastSuccess     *time.Time
}

// databases: semua database dalam cakupan, urut alias (daftar dari db-list, tanpa nama di kode). Bermasalah = aktif dan
// koneksi tidak Terhubung: status A-02 Bermasalah, akun Accurate terputus, atau sinkron terakhir gagal. Database aktif
// yang bermasalah ditampilkan sebagai PROBLEM di kolom Koneksi.
func (s *Service) databases(ctx context.Context, ids []int64) ([]*dbState, error) {
	rows, err := s.pool.Query(ctx, `SELECT d.id, d.public_id, d.alias, d.discovery_status, d.integration_status,
		  d.connection_status, d.point_processing_status, d.last_success_sync_at, d.last_failed_sync_at, a.connection_status
		FROM accurate_databases d JOIN accurate_accounts a ON a.id = d.accurate_account_id
		WHERE $1::bigint[] IS NULL OR d.id = ANY($1) ORDER BY d.alias, d.id`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*dbState
	for rows.Next() {
		d := &dbState{}
		var disc, integ, conn, proc, acct string
		var failed *time.Time
		if err := rows.Scan(&d.id, &d.pub, &d.alias, &disc, &integ, &conn, &proc, &d.lastSuccess, &failed, &acct); err != nil {
			return nil, err
		}
		d.state = integration.DisplayStatus(integ, disc, conn, proc)
		d.active = integ == "ACTIVE"
		failing := failed != nil && (d.lastSuccess == nil || failed.After(*d.lastSuccess))
		d.problem = d.active && (d.state == "PROBLEM" || conn != "CONNECTED" || acct != "CONNECTED" || failing)
		if d.problem {
			d.state = "PROBLEM"
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// todo: "Perlu tindakan" (RO-5). Jenis tampil bila admin boleh melihat antreannya; actionable bila boleh
// mengerjakannya. Admin yang punya minimal satu izin aksi hanya melihat tugas miliknya; admin hanya lihat
// (Manajemen) melihat semua antrean yang boleh dilihat sebagai "Antrean tim". Jumlah 0 tidak dikirim.
// Verifikasi member berjalan lewat mapping (I4a-5), jadi MEMBER_VERIFICATION tidak dikirim terpisah.
func (s *Service) todo(ctx context.Context, sc *scope) ([]todoItem, error) {
	p := admin.PrincipalFrom(ctx)
	type src struct {
		kind, view, act string
		count           func() (int, *time.Time, error)
	}
	q := s.pool
	srcs := []src{
		{"MAPPING_QUEUE", "mappings:view", "mappings:approve", func() (int, *time.Time, error) {
			return mapping.PendingQueue(ctx, q, sc.ids, sc.db)
		}},
		{"REDEMPTION_QUEUE", "redemptions:view", "redemptions:approve", func() (int, *time.Time, error) {
			return rewards.RequestedQueue(ctx, q)
		}},
		{"APPROVALS", "approvals:view", "", nil},
		{"NEEDS_REVIEW", "delivery_orders:view", "delivery_orders:sync", func() (int, *time.Time, error) {
			return transactions.OpenReviews(ctx, q, sc.ids, sc.db)
		}},
		{"SYNC_ERRORS", "sync_logs:view", "sync_logs:sync", func() (int, *time.Time, error) {
			return integration.OpenSyncErrors(ctx, q, sc.ids, sc.db)
		}},
	}
	var all []todoItem
	anyAction := false
	for _, x := range srcs {
		if !p.Has(x.view) {
			continue
		}
		var it todoItem
		var err error
		it.Kind = x.kind
		if x.kind == "APPROVALS" {
			it.Count, it.OldestAt, it.Actionable, err = s.adm.ApprovalQueue(ctx, p, sc.db)
		} else {
			it.Count, it.OldestAt, err = x.count()
			it.Actionable = p.Has(x.act)
		}
		if err != nil {
			return nil, err
		}
		anyAction = anyAction || it.Actionable
		all = append(all, it)
	}
	out := []todoItem{}
	for _, it := range all {
		if it.Count > 0 && (it.Actionable || !anyAction) {
			out = append(out, it)
		}
	}
	return out, nil
}
