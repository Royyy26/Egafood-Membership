package dashboard

// Laporan A-25 (I-7, dokumen 44). Setiap laporan adalah satu kueri SQL yang menghasilkan kolom bernama sesuai
// definisi kolom; mesin di sini menambahkan paging, baris total, dan format nilai yang sama untuk layar dan ekspor.
// Angka memakai definisi Overview (I6b-1–I6b-3): countedDO, notRefunded, poin tertunda, dan lot menurut asal poin.

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/membercat"
	"egafood-membership/backend/internal/platform/httpx"
)

// Jenis kolom. MONEY dan NUMBER dikirim sebagai string desimal; DATE "YYYY-MM-DD"; STATUS kode dengan label di options.
const (
	kText   = "TEXT"
	kInt    = "INT"
	kNumber = "NUMBER"
	kMoney  = "MONEY"
	kDate   = "DATE"
	kMonth  = "MONTH"
	kStatus = "STATUS"
)

type column struct {
	Key     string            `json:"key"`
	Label   string            `json:"label"`
	Kind    string            `json:"kind"`
	Total   bool              `json:"total"`
	Options map[string]string `json:"options,omitempty"`
	tz      bool              // sumber timestamptz: tanggal menurut zona server
}

type option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type filterDef struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Options []option `json:"options"`
}

type chartSpec struct {
	X          string   `json:"x"`
	Series     []string `json:"series"`
	Horizontal bool     `json:"horizontal"`
}

type reportDef struct {
	Type         string      `json:"type"`
	Group        string      `json:"group"` // MEMBER | TRANSACTION | POINT_REWARD
	Label        string      `json:"label"`
	Description  string      `json:"description"`
	Period       bool        `json:"period"`
	CrossCompany bool        `json:"cross_company"` // I7-8: tidak terikat perusahaan
	Filters      []filterDef `json:"filters"`
	Chart        *chartSpec  `json:"chart"`
	Columns      []column    `json:"columns"`
	order        string      // ORDER BY atas kolom keluaran kueri (alias t)
	query        func(rq *reportQuery) (string, []any)
	perCategory  bool                 // kolom per kategori member ditambahkan withOptions (dokumen 51 KM-4)
	cats         []membercat.Category // diisi withOptions
	optioned     bool                 // withOptions sudah diterapkan
}

// reportQuery: masukan satu laporan yang sudah divalidasi.
type reportQuery struct {
	sc       *scope
	from, to time.Time // tanggal (zona server), to inklusif
	filters  map[string]string
	now      time.Time
	cats     []membercat.Category // kategori member, urutan tampil
}

func (rq *reportQuery) fromDate() string     { return rq.from.Format(dateFmt) }
func (rq *reportQuery) toDate() string       { return rq.to.Format(dateFmt) }
func (rq *reportQuery) fromTS() time.Time    { return rq.from }
func (rq *reportQuery) toTS() time.Time      { return rq.to.AddDate(0, 0, 1) }
func (rq *reportQuery) f(key string) *string { return strPtr(rq.filters[key]) }

func strPtr(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

// months: bulan kalender yang beririsan dengan periode, dipotong ke periode agar total sama dengan angka periode.
func (rq *reportQuery) months() (labels []string, startTS, endTS []time.Time, startD, endD []string) {
	end := rq.toTS()
	for m := time.Date(rq.from.Year(), rq.from.Month(), 1, 0, 0, 0, 0, time.Local); m.Before(end); m = m.AddDate(0, 1, 0) {
		s, e := m, m.AddDate(0, 1, 0)
		if s.Before(rq.from) {
			s = rq.from
		}
		if e.After(end) {
			e = end
		}
		labels = append(labels, m.Format("2006-01"))
		startTS, endTS = append(startTS, s), append(endTS, e)
		startD, endD = append(startD, s.Format(dateFmt)), append(endD, e.Format(dateFmt))
	}
	return
}

var (
	accountLabels = map[string]string{"INVITED": "Diundang", "REGISTERED": "Terdaftar", "PENDING_VERIFICATION": "Menunggu verifikasi",
		"VERIFIED": "Terverifikasi", "REJECTED": "Ditolak", "SUSPENDED": "Ditangguhkan", "INACTIVE": "Tidak aktif"}
	linkLabels   = map[string]string{"LINKED": "Terhubung", "UNLINKED": "Tidak terhubung lagi"}
	pointLabels  = map[string]string{"PENDING": "Poin tertunda", "AVAILABLE": "Siap ditukar", "ADJUSTED": "Dikoreksi", "ON_HOLD": "Ditahan"}
	redeemLabels = map[string]string{"REQUESTED": "Diajukan", "APPROVED": "Disetujui", "PROCESSING": "Diproses", "SHIPPED": "Dikirim",
		"COMPLETED": "Selesai", "REJECTED": "Ditolak", "CANCELLED": "Dibatalkan"}
	rewardLabels = map[string]string{"DRAFT": "Draf", "ACTIVE": "Aktif", "INACTIVE": "Nonaktif"}
)

// opts: pilihan filter dalam urutan tetap.
func opts(labels map[string]string, order ...string) []option {
	out := make([]option, 0, len(order))
	for _, k := range order {
		out = append(out, option{k, labels[k]})
	}
	return out
}

var (
	accountOrder = []string{"INVITED", "REGISTERED", "PENDING_VERIFICATION", "VERIFIED", "REJECTED", "SUSPENDED", "INACTIVE"}
	redeemOrder  = []string{"REQUESTED", "APPROVED", "PROCESSING", "SHIPPED", "COMPLETED", "REJECTED", "CANCELLED"}
)

// inScopeMember: member yang terhubung ke database dalam cakupan (sama dengan total member Overview, I6b-2).
const inScopeMember = `($1::bigint[] IS NULL OR EXISTS (SELECT 1 FROM membership_customer_mappings mm
	WHERE mm.membership_id = ms.id AND mm.status = 'LINKED' AND mm.accurate_database_id = ANY($1)))`

func reportDefs() []*reportDef {
	return []*reportDef{
		{
			Type: "MEMBER_REGISTRATION", Group: "MEMBER", Label: "Registrasi member", Period: true,
			Description: "Member yang mendaftar dalam periode. Di cakupan perusahaan: member yang terhubung ke perusahaan itu.",
			Filters: []filterDef{{"category", "Kategori", nil},
				{"account_status", "Status akun", opts(accountLabels, accountOrder...)}},
			Columns: []column{
				{Key: "joined_on", Label: "Tanggal daftar", Kind: kDate, tz: true},
				{Key: "membership_number", Label: "No. member", Kind: kText},
				{Key: "member", Label: "Nama member", Kind: kText},
				{Key: "category", Label: "Kategori", Kind: kStatus},
				{Key: "account_status", Label: "Status akun", Kind: kStatus, Options: accountLabels},
				{Key: "linked_accounts", Label: "Akun pelanggan terhubung", Kind: kInt, Total: true},
			},
			order: "t.joined_on DESC, t._id DESC",
			query: func(rq *reportQuery) (string, []any) {
				return `SELECT ms.id AS _id, ms.joined_at AS joined_on, ms.membership_number, u.name AS member, ms.category,
					  u.account_status, (SELECT count(*) FROM membership_customer_mappings mm WHERE mm.membership_id = ms.id
					    AND mm.status = 'LINKED' AND ($1::bigint[] IS NULL OR mm.accurate_database_id = ANY($1)))::bigint AS linked_accounts
					FROM memberships ms JOIN member_users u ON u.id = ms.member_user_id
					WHERE u.deactivated_at IS NULL AND ms.joined_at >= $2 AND ms.joined_at < $3 AND ` + inScopeMember + `
					  AND ($4::text IS NULL OR ms.category = $4) AND ($5::text IS NULL OR u.account_status = $5)`,
					[]any{rq.sc.ids, rq.fromTS(), rq.toTS(), rq.f("category"), rq.f("account_status")}
			},
		},
		{
			Type: "MEMBER_GROWTH", Group: "MEMBER", Label: "Pertumbuhan member", Period: true,
			Description: "Member baru per bulan per kategori dan jumlah member sampai akhir bulan.",
			Filters:     []filterDef{{"category", "Kategori", nil}},
			Chart:       &chartSpec{X: "month", Series: []string{"new_members"}},
			// Kolom "<kategori> baru" disisipkan setelah Bulan oleh withOptions, satu per kategori member.
			Columns: []column{
				{Key: "month", Label: "Bulan", Kind: kMonth},
				{Key: "new_members", Label: "Member baru", Kind: kInt, Total: true},
				{Key: "cumulative", Label: "Total member", Kind: kInt},
			},
			perCategory: true,
			order:       "t._ord",
			query: func(rq *reportQuery) (string, []any) {
				labels, s, e, _, _ := rq.months()
				args := []any{rq.sc.ids, labels, s, e, rq.f("category")}
				perCat := ""
				for _, c := range rq.cats {
					args = append(args, c.Code)
					perCat += fmt.Sprintf("count(m.joined_at) FILTER (WHERE m.category = $%d AND m.joined_at >= b.s)::bigint AS %s,\n",
						len(args), categoryKey(c.Code))
				}
				return `SELECT b.label AS month, b.ord AS _ord, ` + perCat + `
					  count(m.joined_at) FILTER (WHERE m.joined_at >= b.s)::bigint AS new_members,
					  count(m.joined_at)::bigint AS cumulative
					FROM unnest($2::text[], $3::timestamptz[], $4::timestamptz[]) WITH ORDINALITY AS b(label, s, e, ord)
					LEFT JOIN (SELECT ms.joined_at, ms.category FROM memberships ms JOIN member_users u ON u.id = ms.member_user_id
					  WHERE u.deactivated_at IS NULL AND ` + inScopeMember + ` AND ($5::text IS NULL OR ms.category = $5)) m
					  ON m.joined_at < b.e
					GROUP BY b.label, b.ord`, args
			},
		},
		{
			Type: "CUSTOMER_ACTIVITY", Group: "MEMBER", Label: "Aktivitas customer", Period: true,
			Description: "Customer Accurate dengan faktur dihitung dalam periode, beserta member pemilik poinnya.",
			Filters: []filterDef{{"category", "Kategori member", nil},
				{"mapping_status", "Status mapping", opts(linkLabels, "LINKED", "UNLINKED")}},
			Columns: []column{
				{Key: "company", Label: "Perusahaan", Kind: kText},
				{Key: "customer_no", Label: "No. pelanggan", Kind: kText},
				{Key: "customer_name", Label: "Nama customer", Kind: kText},
				{Key: "member", Label: "Member", Kind: kText},
				{Key: "category", Label: "Kategori", Kind: kStatus},
				{Key: "mapping_status", Label: "Mapping", Kind: kStatus, Options: linkLabels},
				{Key: "delivery_orders", Label: "Faktur", Kind: kInt, Total: true},
				{Key: "counted_amount", Label: "Nilai dihitung", Kind: kMoney, Total: true},
				{Key: "points", Label: "Poin terbit", Kind: kInt, Total: true},
				{Key: "last_do", Label: "Faktur terakhir", Kind: kDate},
			},
			order: "t.counted_amount DESC, t._db, t._cust",
			query: func(rq *reportQuery) (string, []any) {
				return `SELECT db.alias AS company, x.customer_no, c.name AS customer_name, m.member, m.category,
					  CASE WHEN m.linked THEN 'LINKED' ELSE 'UNLINKED' END AS mapping_status,
					  x.delivery_orders, x.counted_amount, x.points, x.last_do, x.dbid AS _db, x.cust AS _cust
					FROM (SELECT d.accurate_database_id AS dbid, d.accurate_customer_id AS cust, max(d.customer_no) AS customer_no,
					    count(*)::bigint AS delivery_orders, sum(d.total_eligible_amount) AS counted_amount, max(d.trans_date) AS last_do,
					    COALESCE(sum((SELECT sum(l.points) FROM point_ledger l WHERE l.delivery_order_id = d.id
					      AND l.entry_type = 'EARNING')), 0)::bigint AS points,
					    (array_agg((SELECT a.membership_id FROM point_accruals a WHERE a.delivery_order_id = d.id
					      AND a.membership_id IS NOT NULL AND a.state <> 'REVERSED' ORDER BY a.id DESC LIMIT 1)
					      ORDER BY d.trans_date DESC, d.id DESC))[1] AS membership_id
					  FROM delivery_orders d WHERE ` + countedDO + ` AND d.trans_date BETWEEN $2::date AND $3::date
					  GROUP BY 1, 2) x
					JOIN accurate_databases db ON db.id = x.dbid
					LEFT JOIN accurate_customers c ON c.accurate_database_id = x.dbid AND c.accurate_customer_id = x.cust
					LEFT JOIN LATERAL (SELECT u.name AS member, ms.category, EXISTS (SELECT 1 FROM membership_customer_mappings mm
					    WHERE mm.membership_id = ms.id AND mm.accurate_database_id = x.dbid AND mm.accurate_customer_id = x.cust
					      AND mm.status = 'LINKED') AS linked
					  FROM memberships ms JOIN member_users u ON u.id = ms.member_user_id WHERE ms.id = x.membership_id) m ON true
					WHERE ($4::text IS NULL OR m.category = $4)
					  AND ($5::text IS NULL OR (CASE WHEN m.linked THEN 'LINKED' ELSE 'UNLINKED' END) = $5)`,
					[]any{rq.sc.ids, rq.fromDate(), rq.toDate(), rq.f("category"), rq.f("mapping_status")}
			},
		},
		{
			// Sama dengan layar Ringkasan member (dokumen 51 KM-2, Q-1): revenue = nilai neto semua baris faktur
			// (revisi terakhir) dari customer yang terhubung ke member, tanggal faktur dalam periode.
			Type: "MEMBER_SUMMARY", Group: "MEMBER", Label: "Ringkasan member", Period: true,
			Description: "Per member: kategori, revenue faktur dalam periode, nilai produk program, dan poin.",
			Filters:     []filterDef{{"category", "Kategori", nil}},
			Columns: []column{
				{Key: "membership_number", Label: "No. member", Kind: kText},
				{Key: "member", Label: "Nama member", Kind: kText},
				{Key: "company_name", Label: "Nama usaha", Kind: kText},
				{Key: "category", Label: "Kategori", Kind: kStatus},
				{Key: "invoices", Label: "Faktur", Kind: kInt, Total: true},
				{Key: "revenue", Label: "Revenue", Kind: kMoney, Total: true},
				{Key: "counted_amount", Label: "Nilai produk program", Kind: kMoney, Total: true},
				{Key: "points_earned", Label: "Poin terkumpul", Kind: kInt, Total: true},
				{Key: "points_available", Label: "Poin tersedia", Kind: kInt, Total: true},
			},
			order: "t.revenue DESC, t.member, t._id",
			query: func(rq *reportQuery) (string, []any) {
				return `SELECT ms.id AS _id, ms.membership_number, u.name AS member, ms.company_name, ms.category,
					  COALESCE(r.invoices, 0)::bigint AS invoices, COALESCE(r.revenue, 0)::numeric(18,2) AS revenue,
					  COALESCE(r.counted, 0)::numeric(18,2) AS counted_amount,
					  COALESCE(b.lifetime_earned, 0)::bigint AS points_earned, COALESCE(b.available, 0)::bigint AS points_available
					FROM memberships ms JOIN member_users u ON u.id = ms.member_user_id
					LEFT JOIN point_balances b ON b.membership_id = ms.id AND b.point_type = 'REWARD'
					LEFT JOIN LATERAL (SELECT count(*) AS invoices, sum(x.net) AS revenue,
					    sum(COALESCE(d.total_eligible_amount, 0)) AS counted
					  FROM membership_customer_mappings mm
					  JOIN delivery_orders d ON d.accurate_database_id = mm.accurate_database_id
					    AND d.accurate_customer_id = mm.accurate_customer_id
					  CROSS JOIN LATERAL (SELECT COALESCE(sum(l.net_amount), 0) AS net
					    FROM delivery_order_revisions rv JOIN delivery_order_lines l ON l.revision_id = rv.id
					    WHERE rv.delivery_order_id = d.id AND rv.revision_no = d.current_revision_no) x
					  WHERE mm.membership_id = ms.id AND mm.status = 'LINKED'
					    AND ($1::bigint[] IS NULL OR mm.accurate_database_id = ANY($1))
					    AND NOT d.deleted_in_source AND d.processing_status <> 'IGNORED'
					    AND d.trans_date BETWEEN $2::date AND $3::date) r ON true
					WHERE u.anonymized_at IS NULL
					  AND ($1::bigint[] IS NULL OR EXISTS (SELECT 1 FROM membership_customer_mappings sm
					    WHERE sm.membership_id = ms.id AND sm.accurate_database_id = ANY($1)))
					  AND ($4::text IS NULL OR ms.category = $4)`,
					[]any{rq.sc.ids, rq.fromDate(), rq.toDate(), rq.f("category")}
			},
		},
		{
			Type: "DELIVERY_ORDERS", Group: "TRANSACTION", Label: "Transaksi faktur", Period: true,
			Description: "Faktur dihitung dalam periode (tanggal faktur) dengan poin dan status poinnya.",
			Filters:     []filterDef{{"point_status", "Status poin", opts(pointLabels, "PENDING", "AVAILABLE", "ADJUSTED", "ON_HOLD")}},
			Columns: []column{
				{Key: "trans_date", Label: "Tanggal faktur", Kind: kDate},
				{Key: "company", Label: "Perusahaan", Kind: kText},
				{Key: "do_number", Label: "No. faktur", Kind: kText},
				{Key: "customer_no", Label: "No. pelanggan", Kind: kText},
				{Key: "customer_name", Label: "Nama customer", Kind: kText},
				{Key: "member", Label: "Member", Kind: kText},
				{Key: "counted_amount", Label: "Nilai dihitung", Kind: kMoney, Total: true},
				{Key: "points", Label: "Poin", Kind: kInt, Total: true},
				{Key: "point_status", Label: "Status poin", Kind: kStatus, Options: pointLabels},
			},
			order: "t.trans_date DESC, t._id DESC",
			query: func(rq *reportQuery) (string, []any) {
				return `SELECT d.trans_date, db.alias AS company, d.do_number, d.customer_no, c.name AS customer_name, u.name AS member,
					  d.total_eligible_amount AS counted_amount, a.points, a.point_status, d.id AS _id
					FROM delivery_orders d JOIN accurate_databases db ON db.id = d.accurate_database_id
					LEFT JOIN accurate_customers c ON c.accurate_database_id = d.accurate_database_id
					  AND c.accurate_customer_id = d.accurate_customer_id
					JOIN LATERAL (SELECT sum(a.target_points)::bigint AS points, (array_agg(a.state ORDER BY a.id DESC))[1] AS point_status,
					    (array_agg(a.membership_id ORDER BY a.id DESC))[1] AS mid
					  FROM point_accruals a WHERE a.delivery_order_id = d.id AND a.membership_id IS NOT NULL AND a.state <> 'REVERSED') a ON true
					LEFT JOIN memberships ms ON ms.id = a.mid LEFT JOIN member_users u ON u.id = ms.member_user_id
					WHERE ` + countedDO + ` AND d.trans_date BETWEEN $2::date AND $3::date
					  AND ($4::text IS NULL OR a.point_status = $4)`,
					[]any{rq.sc.ids, rq.fromDate(), rq.toDate(), rq.f("point_status")}
			},
		},
		{
			Type: "SALES", Group: "TRANSACTION", Label: "Penjualan", Period: true,
			Description: "Jumlah faktur dan nilai dihitung per bulan.",
			Chart:       &chartSpec{X: "month", Series: []string{"counted_amount"}},
			Columns: []column{
				{Key: "month", Label: "Bulan", Kind: kMonth},
				{Key: "delivery_orders", Label: "Faktur", Kind: kInt, Total: true},
				{Key: "counted_amount", Label: "Nilai dihitung", Kind: kMoney, Total: true},
			},
			order: "t._ord",
			query: func(rq *reportQuery) (string, []any) {
				labels, _, _, s, e := rq.months()
				return `SELECT b.label AS month, b.ord AS _ord, count(d.id)::bigint AS delivery_orders,
					  COALESCE(sum(d.total_eligible_amount), 0) AS counted_amount
					FROM unnest($2::text[], $3::date[], $4::date[]) WITH ORDINALITY AS b(label, s, e, ord)
					LEFT JOIN delivery_orders d ON d.trans_date >= b.s AND d.trans_date < b.e AND ` + countedDO + `
					GROUP BY b.label, b.ord`,
					[]any{rq.sc.ids, labels, s, e}
			},
		},
		{
			Type: "PRODUCT_PERFORMANCE", Group: "TRANSACTION", Label: "Performa produk", Period: true,
			Description: "Produk program pada revisi terakhir faktur dihitung dalam periode, setelah retur (sama dengan mesin poin).",
			Columns: []column{
				{Key: "company", Label: "Perusahaan", Kind: kText},
				{Key: "item_no", Label: "Kode produk", Kind: kText},
				{Key: "item_name", Label: "Nama produk", Kind: kText},
				{Key: "quantity", Label: "Jumlah", Kind: kNumber},
				{Key: "unit", Label: "Satuan", Kind: kText},
				{Key: "delivery_orders", Label: "Faktur", Kind: kInt},
				{Key: "counted_amount", Label: "Nilai dihitung", Kind: kMoney, Total: true},
			},
			order: "t.counted_amount DESC, t._db, t._item",
			query: func(rq *reportQuery) (string, []any) {
				// Retur dikurangkan per DO dan item seperti mesin poin (calc.go): nilai retur = nilai dihitung baris item ×
				// qty retur / qty item di DO, dibatasi qty DO. Retur yang diabaikan admin atau terhapus di sumber tidak dihitung.
				return `WITH per AS (
					  SELECT d.id AS do_id, d.accurate_database_id AS _db, l.accurate_item_id AS _item, max(l.item_no) AS item_no,
					    max(l.item_name) AS item_name, sum(l.quantity) AS qty, min(l.unit_name) AS u1, max(l.unit_name) AS u2,
					    sum(l.eligible_amount) FILTER (WHERE l.is_eligible) AS amt
					  FROM delivery_orders d
					  JOIN delivery_order_revisions rv ON rv.delivery_order_id = d.id AND rv.revision_no = d.current_revision_no
					  JOIN delivery_order_lines l ON l.revision_id = rv.id
					  WHERE ` + countedDO + ` AND d.trans_date BETWEEN $2::date AND $3::date
					  GROUP BY d.id, d.accurate_database_id, l.accurate_item_id
					  HAVING bool_or(l.is_eligible)
					), ret AS (
					  SELECT COALESCE(r.delivery_order_id, r.linked_delivery_order_id) AS do_id, rl.accurate_item_id AS _item,
					    sum(rl.quantity) AS qty
					  FROM sales_returns r JOIN sales_return_lines rl ON rl.sales_return_id = r.id
					  WHERE NOT r.deleted_in_source AND r.review_status <> 'IGNORED'
					    AND COALESCE(r.delivery_order_id, r.linked_delivery_order_id) IN (SELECT do_id FROM per)
					  GROUP BY 1, 2
					), net AS (
					  SELECT p.*, LEAST(COALESCE(x.qty, 0), p.qty) AS rqty FROM per p LEFT JOIN ret x USING (do_id, _item)
					)
					SELECT db.alias AS company, max(n.item_no) AS item_no, max(n.item_name) AS item_name,
					  sum(n.qty - n.rqty) AS quantity,
					  CASE WHEN min(n.u1) IS DISTINCT FROM max(n.u2) THEN 'campuran' ELSE max(n.u2) END AS unit,
					  count(*)::bigint AS delivery_orders,
					  sum(n.amt - CASE WHEN n.qty > 0 THEN round(n.amt * n.rqty / n.qty, 2) ELSE 0 END) AS counted_amount,
					  n._db, n._item
					FROM net n JOIN accurate_databases db ON db.id = n._db
					GROUP BY db.alias, n._db, n._item`,
					[]any{rq.sc.ids, rq.fromDate(), rq.toDate()}
			},
		},
		{
			Type: "POINT_DISTRIBUTION", Group: "POINT_REWARD", Label: "Distribusi poin", Period: true,
			Description: "Per perusahaan: faktur dan poin terbit menurut tanggal faktur, poin tertunda saat ini, dan poin dibatalkan dalam periode.",
			Chart:       &chartSpec{X: "company", Series: []string{"points_issued"}, Horizontal: true},
			Columns: []column{
				{Key: "company", Label: "Perusahaan", Kind: kText},
				{Key: "delivery_orders", Label: "Faktur", Kind: kInt, Total: true},
				{Key: "counted_amount", Label: "Nilai dihitung", Kind: kMoney, Total: true},
				{Key: "points_issued", Label: "Poin terbit", Kind: kInt, Total: true},
				{Key: "points_pending", Label: "Poin tertunda", Kind: kInt, Total: true},
				{Key: "points_cancelled", Label: "Poin dibatalkan", Kind: kInt, Total: true},
			},
			order: "t.company, t._id",
			query: func(rq *reportQuery) (string, []any) {
				return `SELECT db.alias AS company, db.id AS _id,
					  (SELECT count(*) FROM delivery_orders d WHERE ` + countedDO + ` AND d.accurate_database_id = db.id
					    AND d.trans_date BETWEEN $2::date AND $3::date)::bigint AS delivery_orders,
					  (SELECT COALESCE(sum(d.total_eligible_amount), 0) FROM delivery_orders d WHERE ` + countedDO + `
					    AND d.accurate_database_id = db.id AND d.trans_date BETWEEN $2::date AND $3::date) AS counted_amount,
					  (SELECT COALESCE(sum(l.points), 0) FROM point_ledger l JOIN delivery_orders d ON d.id = l.delivery_order_id
					    WHERE l.entry_type = 'EARNING' AND l.accurate_database_id = db.id
					      AND d.trans_date BETWEEN $2::date AND $3::date)::bigint AS points_issued,
					  (SELECT COALESCE(sum(target_points), 0) FROM point_accruals WHERE state IN ('PENDING', 'ON_HOLD')
					    AND accurate_database_id = db.id)::bigint AS points_pending,
					  (SELECT COALESCE(-sum(l.points), 0) FROM point_ledger l WHERE l.entry_type = 'REVERSAL'
					    AND l.accurate_database_id = db.id AND l.created_at >= $4 AND l.created_at < $5)::bigint AS points_cancelled
					FROM accurate_databases db WHERE $1::bigint[] IS NULL OR db.id = ANY($1)`,
					[]any{rq.sc.ids, rq.fromDate(), rq.toDate(), rq.fromTS(), rq.toTS()}
			},
		},
		{
			Type: "REDEMPTIONS", Group: "POINT_REWARD", Label: "Penukaran poin", Period: true, CrossCompany: true,
			Description: "Pengajuan penukaran dalam periode (tanggal diajukan).",
			Filters:     []filterDef{{"status", "Status", opts(redeemLabels, redeemOrder...)}},
			Columns: []column{
				{Key: "requested_on", Label: "Tanggal diajukan", Kind: kDate, tz: true},
				{Key: "redemption_number", Label: "No. penukaran", Kind: kText},
				{Key: "member", Label: "Member", Kind: kText},
				{Key: "reward", Label: "Reward", Kind: kText},
				{Key: "points_used", Label: "Poin", Kind: kInt, Total: true},
				{Key: "status", Label: "Status", Kind: kStatus, Options: redeemLabels},
			},
			order: "t.requested_on DESC, t._id DESC",
			query: func(rq *reportQuery) (string, []any) {
				return `SELECT r.id AS _id, r.requested_at AS requested_on, r.redemption_number, u.name AS member,
					  COALESCE(r.reward_snapshot->>'name', rw.name) AS reward, r.points_used, r.status
					FROM redemptions r JOIN memberships ms ON ms.id = r.membership_id JOIN member_users u ON u.id = ms.member_user_id
					LEFT JOIN rewards rw ON rw.id = r.reward_id
					WHERE r.requested_at >= $1 AND r.requested_at < $2 AND ($3::text IS NULL OR r.status = $3)`,
					[]any{rq.fromTS(), rq.toTS(), rq.f("status")}
			},
		},
		{
			Type: "REWARD_PERFORMANCE", Group: "POINT_REWARD", Label: "Performa reward", Period: true, CrossCompany: true,
			Description: "Per reward: penukaran yang diajukan dalam periode (tanpa yang ditolak atau batal), poin ditukar yang disetujui dalam periode, dan stok saat ini.",
			Filters:     []filterDef{{"reward_category", "Kategori reward", nil}}, // pilihan dari data (reward_categories)
			Columns: []column{
				{Key: "category", Label: "Kategori", Kind: kText},
				{Key: "reward", Label: "Reward", Kind: kText},
				{Key: "reward_status", Label: "Status", Kind: kStatus, Options: rewardLabels},
				{Key: "required_points", Label: "Poin per penukaran", Kind: kInt},
				{Key: "redemptions", Label: "Penukaran", Kind: kInt, Total: true},
				{Key: "points_redeemed", Label: "Poin ditukar", Kind: kInt, Total: true},
				{Key: "stock", Label: "Stok", Kind: kInt},
			},
			order: "t.redemptions DESC, t.points_redeemed DESC, t._id",
			query: func(rq *reportQuery) (string, []any) {
				return `SELECT rw.id AS _id, rc.name AS category, rw.name AS reward, rw.status AS reward_status,
					  rw.required_points::bigint AS required_points,
					  (SELECT count(*) FROM redemptions r WHERE r.reward_id = rw.id AND r.requested_at >= $1 AND r.requested_at < $2
					    AND r.status NOT IN ('REJECTED', 'CANCELLED'))::bigint AS redemptions,
					  (SELECT COALESCE(sum(r.points_used), 0) FROM redemptions r WHERE r.reward_id = rw.id
					    AND r.approved_at >= $1 AND r.approved_at < $2 AND ` + notRefunded + `)::bigint AS points_redeemed,
					  rw.stock::bigint AS stock
					FROM rewards rw LEFT JOIN reward_categories rc ON rc.id = rw.category_id
					WHERE rw.deleted_at IS NULL AND ($3::text IS NULL OR rc.public_id::text = $3)`,
					[]any{rq.fromTS(), rq.toTS(), rq.f("reward_category")}
			},
		},
		{
			Type: "POINT_LIABILITY", Group: "POINT_REWARD", Label: "Liabilitas poin",
			Description: "Saat ini, per perusahaan asal poin: poin siap ditukar, poin tertunda, dan poin yang kedaluwarsa dalam tiga bulan ke depan. Dalam poin (nilai Rupiah menunggu OBD-02).",
			Chart:       &chartSpec{X: "company", Series: []string{"available"}, Horizontal: true},
			Columns: []column{
				{Key: "company", Label: "Perusahaan asal poin", Kind: kText},
				{Key: "available", Label: "Siap ditukar", Kind: kInt, Total: true},
				{Key: "pending", Label: "Tertunda", Kind: kInt, Total: true},
				{Key: "expiring_1", Label: "Kedaluwarsa ≤ 1 bulan", Kind: kInt, Total: true},
				{Key: "expiring_2", Label: "Kedaluwarsa 1–2 bulan", Kind: kInt, Total: true},
				{Key: "expiring_3", Label: "Kedaluwarsa 2–3 bulan", Kind: kInt, Total: true},
			},
			order: "t._ord, t.company, t._id",
			query: func(rq *reportQuery) (string, []any) {
				n := rq.now
				lot := func(w string) string {
					return `(SELECT COALESCE(sum(remaining_points), 0) FROM point_lots WHERE remaining_points > 0 AND ` + w + `)::bigint`
				}
				exp := func(a, b string) string { return "expires_at > " + a + " AND expires_at <= " + b }
				cols := func(match string) string {
					return lot(match+` AND (expires_at IS NULL OR expires_at > $2)`) + ` AS available, ` +
						`(SELECT COALESCE(sum(target_points), 0) FROM point_accruals WHERE state IN ('PENDING', 'ON_HOLD') AND ` +
						strings.ReplaceAll(match, "accurate_database_id", "point_accruals.accurate_database_id") + `)::bigint AS pending, ` +
						lot(match+" AND "+exp("$2", "$3")) + ` AS expiring_1, ` + lot(match+" AND "+exp("$3", "$4")) + ` AS expiring_2, ` +
						lot(match+" AND "+exp("$4", "$5")) + ` AS expiring_3`
				}
				// Lot tanpa perusahaan asal (mis. bonus manual) hanya tampil di konsolidasi tanpa data scope.
				return `SELECT db.alias AS company, db.id AS _id, 0 AS _ord, ` + cols("accurate_database_id = db.id") + `
					FROM accurate_databases db WHERE $1::bigint[] IS NULL OR db.id = ANY($1)
					UNION ALL
					SELECT * FROM (SELECT NULL::text AS company, NULL::bigint AS _id, 1 AS _ord, ` + cols("accurate_database_id IS NULL") + `) z
					WHERE $1::bigint[] IS NULL AND (z.available > 0 OR z.expiring_1 > 0 OR z.expiring_2 > 0 OR z.expiring_3 > 0)`,
					[]any{rq.sc.ids, n, n.AddDate(0, 1, 0), n.AddDate(0, 2, 0), n.AddDate(0, 3, 0)}
			},
		},
	}
}

var reportIndex = func() map[string]*reportDef {
	m := map[string]*reportDef{}
	for _, d := range reportDefs() {
		m[d.Type] = d
	}
	return m
}()

// Tidak ada perusahaan: label baris lot tanpa asal perusahaan di Liabilitas poin.
const noCompanyLabel = "Tanpa perusahaan asal"

const reportPageSize = 50

// rewardCategoryOptions: pilihan filter kategori reward dari data.
func (s *Service) rewardCategoryOptions(ctx context.Context) ([]option, error) {
	rows, err := s.pool.Query(ctx, `SELECT public_id::text, name FROM reward_categories ORDER BY sort_order, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []option{}
	for rows.Next() {
		var o option
		if err := rows.Scan(&o.Value, &o.Label); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// categoryKey: nama kolom laporan untuk satu kategori. Kode kategori dijamin [A-Z][A-Z0-9_] (CHECK member_categories).
func categoryKey(code string) string { return "cat_" + strings.ToLower(code) }

// reportDef: definisi laporan dengan pilihan dari data, atau nil bila jenis tidak dikenal.
func (s *Service) reportDef(ctx context.Context, typ string) (*reportDef, error) {
	d := reportIndex[typ]
	if d == nil {
		return nil, nil
	}
	return s.withOptions(ctx, d)
}

// withOptions: salinan definisi dengan pilihan filter dan kolom kategori dari data. Aman dipanggil ulang.
func (s *Service) withOptions(ctx context.Context, d *reportDef) (*reportDef, error) {
	if d.optioned {
		return d, nil
	}
	cats, err := membercat.List(ctx, s.pool)
	if err != nil {
		return nil, err
	}
	names := membercat.Names(cats)
	c := *d
	c.optioned, c.cats = true, cats
	c.Columns = make([]column, 0, len(d.Columns)+len(cats))
	for _, col := range d.Columns {
		if col.Key == "category" {
			col.Options = names
		}
		c.Columns = append(c.Columns, col)
		if d.perCategory && col.Key == "month" {
			for _, k := range cats {
				c.Columns = append(c.Columns, column{Key: categoryKey(k.Code), Label: k.Name + " baru", Kind: kInt, Total: true})
			}
		}
	}
	c.Filters = make([]filterDef, len(d.Filters))
	copy(c.Filters, d.Filters)
	for i, f := range c.Filters {
		if f.Key == "category" {
			o := make([]option, 0, len(cats))
			for _, k := range cats {
				o = append(o, option{k.Code, k.Name})
			}
			c.Filters[i].Options = o
		}
		if f.Key == "reward_category" {
			o, err := s.rewardCategoryOptions(ctx)
			if err != nil {
				return nil, err
			}
			c.Filters[i].Options = o
		}
	}
	return &c, nil
}

func (s *Service) handleReportList(w http.ResponseWriter, r *http.Request) error {
	out := []*reportDef{}
	for _, d := range reportDefs() {
		c, err := s.withOptions(r.Context(), d)
		if err != nil {
			return err
		}
		out = append(out, c)
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// parseReport: jenis, cakupan, periode, dan filter dari parameter (layar) atau dari ekspor tersimpan.
// get mengembalikan nilai parameter; filter yang tidak dikenal diabaikan, nilai yang tidak dikenal → 422.
func (s *Service) parseReport(ctx context.Context, d *reportDef, sc *scope, get func(string) string) (*reportQuery, error) {
	now := s.now()
	rq := &reportQuery{sc: sc, now: now, filters: map[string]string{}}
	today := day(now)
	rq.from, rq.to = today.AddDate(0, 0, -29), today
	if d.Period {
		from, to, err := periodOf(get, today)
		if err != nil {
			return nil, err
		}
		rq.from, rq.to = from, to
	}
	c, err := s.withOptions(ctx, d)
	if err != nil {
		return nil, err
	}
	rq.cats = c.cats
	bad := httpx.Fields{}
	for _, f := range c.Filters {
		v := get(f.Key)
		if v == "" {
			continue
		}
		ok := false
		for _, o := range f.Options {
			ok = ok || o.Value == v
		}
		if !ok {
			bad.Add(f.Key, "INVALID")
			continue
		}
		rq.filters[f.Key] = v
	}
	return rq, bad.Err()
}

// periodOf: sama dengan period Overview, dari fungsi pembaca parameter.
func periodOf(get func(string) string, today time.Time) (time.Time, time.Time, error) {
	r, _ := http.NewRequest(http.MethodGet, "/", nil)
	q := r.URL.Query()
	for _, k := range []string{"from", "to"} {
		if v := get(k); v != "" {
			q.Set(k, v)
		}
	}
	r.URL.RawQuery = q.Encode()
	return period(r, today)
}

type reportResult struct {
	Type         string            `json:"type"`
	Scope        overviewScope     `json:"scope"`
	Period       *periodOut        `json:"period"`
	GeneratedAt  time.Time         `json:"generated_at"`
	CrossCompany bool              `json:"cross_company"`
	Filters      map[string]string `json:"filters"`
	Columns      []column          `json:"columns"`
	Rows         []map[string]any  `json:"rows"`
	Totals       map[string]any    `json:"totals"`
	RowCount     int64             `json:"row_count"`
	Page         int               `json:"page"`
	PageSize     int               `json:"page_size"`
	NextCursor   *string           `json:"next_cursor"`
}

type overviewScope struct {
	Consolidated bool              `json:"consolidated"`
	Company      *admin.CompanyRef `json:"company"`
}

type periodOut struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// outer: SELECT atas kolom laporan dengan format nilai seragam (teks/bigint/null).
func outerCols(d *reportDef) string {
	parts := make([]string, 0, len(d.Columns))
	for _, c := range d.Columns {
		k := "t." + c.Key
		switch {
		case c.Kind == kMoney:
			k += "::numeric(18,2)::text"
		case c.Kind == kNumber:
			k = "trim_scale(" + k + "::numeric)::text"
		case c.Kind == kDate && !c.tz:
			k = "to_char(" + k + ", 'YYYY-MM-DD')"
		}
		parts = append(parts, k+" AS "+c.Key)
	}
	return strings.Join(parts, ", ")
}

func totalCols(d *reportDef) (string, []string) {
	parts := []string{"count(*)::bigint"}
	var keys []string
	for _, c := range d.Columns {
		if !c.Total {
			continue
		}
		k := "COALESCE(sum(t." + c.Key + "), 0)"
		switch c.Kind {
		case kMoney:
			k += "::numeric(18,2)::text"
		case kNumber:
			k = "trim_scale(" + k + "::numeric)::text"
		default:
			k += "::bigint"
		}
		parts = append(parts, k)
		keys = append(keys, c.Key)
	}
	return strings.Join(parts, ", "), keys
}

// fetchRows: baris laporan [offset, offset+limit); limit < 0 = semua.
func (s *Service) fetchRows(ctx context.Context, d *reportDef, rq *reportQuery, limit, offset int) ([]map[string]any, error) {
	inner, args := d.query(rq)
	sql := "SELECT " + outerCols(d) + " FROM (" + inner + ") t ORDER BY " + d.order
	if limit >= 0 {
		sql += " LIMIT " + itoa(limit) + " OFFSET " + itoa(offset)
	}
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			return nil, err
		}
		m := make(map[string]any, len(d.Columns))
		for i, c := range d.Columns {
			v := vals[i]
			if t, ok := v.(time.Time); ok {
				v = t.In(time.Local).Format(dateFmt)
			}
			if v == nil && c.Key == "company" && d.Type == "POINT_LIABILITY" {
				v = noCompanyLabel
			}
			m[c.Key] = v
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Service) fetchTotals(ctx context.Context, d *reportDef, rq *reportQuery) (int64, map[string]any, error) {
	inner, args := d.query(rq)
	sel, keys := totalCols(d)
	dst := make([]any, len(keys)+1)
	var n int64
	dst[0] = &n
	vals := make([]any, len(keys))
	for i := range keys {
		dst[i+1] = &vals[i]
	}
	if err := s.pool.QueryRow(ctx, "SELECT "+sel+" FROM ("+inner+") t", args...).Scan(dst...); err != nil {
		return 0, nil, err
	}
	tot := map[string]any{}
	for i, k := range keys {
		tot[k] = vals[i]
	}
	return n, tot, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func (s *Service) newResult(d *reportDef, rq *reportQuery) *reportResult {
	res := &reportResult{Type: d.Type, GeneratedAt: rq.now, CrossCompany: d.CrossCompany, Filters: rq.filters, Columns: d.Columns}
	res.Scope.Consolidated = rq.sc.db == nil
	res.Scope.Company = rq.sc.company
	if d.Period {
		res.Period = &periodOut{rq.fromDate(), rq.toDate()}
	}
	return res
}

func (s *Service) handleReport(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	d, err := s.reportDef(ctx, chi.URLParam(r, "type"))
	if err != nil {
		return err
	}
	if d == nil {
		return httpx.ErrNotFound()
	}
	sc, err := s.scopeOf(ctx, r)
	if err != nil {
		return err
	}
	rq, err := s.parseReport(ctx, d, sc, r.URL.Query().Get)
	if err != nil {
		return err
	}
	// Halaman bernomor (page, page_size; dokumen 19 §2). cursor dari versi awal tetap diterima.
	page, err := httpx.IntQuery(r, "page", 1, 1, 1_000_000)
	if err != nil {
		return err
	}
	size, err := httpx.IntQuery(r, "page_size", reportPageSize, 1, 100)
	if err != nil {
		return err
	}
	offset := (page - 1) * size
	if c := r.URL.Query().Get("cursor"); c != "" {
		n, err := s.cursors.Decode(c)
		if err != nil || n < 0 {
			return httpx.Fields{"cursor": "INVALID"}.Err()
		}
		offset = int(n)
		page = offset/size + 1
	}
	res := s.newResult(d, rq)
	if res.RowCount, res.Totals, err = s.fetchTotals(ctx, d, rq); err != nil {
		return err
	}
	res.Page, res.PageSize = page, size
	if res.Rows, err = s.fetchRows(ctx, d, rq, size, offset); err != nil {
		return err
	}
	if next := offset + size; int64(next) < res.RowCount {
		c := s.cursors.Encode(int64(next))
		res.NextCursor = &c
	}
	httpx.Data(w, 200, res, nil)
	return nil
}

// statusLabel: label kolom STATUS untuk ekspor.
func statusLabel(c column, v any) string {
	s, _ := v.(string)
	if l, ok := c.Options[s]; ok {
		return l
	}
	return s
}
