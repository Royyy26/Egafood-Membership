package transactions

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/platform/httpx"
)

// Transaksi belum diklaim per customer (A-14, dokumen 35 §4). Satu baris per customer Accurate yang punya accrual
// UNCLAIMED. DO yang sedang ditinjau atau diabaikan tidak dihitung, sama dengan tab Belum diklaim A-13.
//
// Dua jenis accrual UNCLAIMED dipisah (keputusan I4b-1, menjawab konflik MP-6 dan HD-6):
//   - belum pernah dimiliki siapa pun: ikut diklaim otomatis saat mapping customer itu disetujui (Contoh 5);
//   - dilepas dari mapping yang dicabut (punya ledger): tidak diklaim otomatis (MP-6) dan ditandai "perlu
//     ditetapkan admin". Aksi penetapannya belum ada.

const unclaimedBase = `
	SELECT a.accurate_database_id AS dbid, d.accurate_customer_id AS cid, d.id AS do_id, d.trans_date,
	       a.target_points, a.claim_deadline,
	       EXISTS (SELECT 1 FROM point_ledger l WHERE l.point_accrual_id = a.id) AS released
	FROM point_accruals a JOIN delivery_orders d ON d.id = a.delivery_order_id
	WHERE a.state = 'UNCLAIMED' AND a.membership_id IS NULL AND d.processing_status = 'OK' AND NOT d.deleted_in_source
	  AND a.claim_deadline >= $3::date
	  AND ($1::bigint[] IS NULL OR a.accurate_database_id = ANY($1))
	  AND ($2::bigint IS NULL OR a.accurate_database_id = $2)`

// unclaimedAgg: agregat per customer. Batas terdekat dihitung dari semua accrual UNCLAIMED customer itu karena
// keduanya bisa lewat batas.
const unclaimedAgg = `
	WITH u AS (` + unclaimedBase + `),
	g AS (
	  SELECT dbid, cid,
	         count(DISTINCT do_id) FILTER (WHERE NOT released) AS dos,
	         coalesce(sum(target_points) FILTER (WHERE NOT released), 0) AS pts,
	         count(DISTINCT do_id) FILTER (WHERE released) AS rel_dos,
	         coalesce(sum(target_points) FILTER (WHERE released), 0) AS rel_pts,
	         min(trans_date) AS oldest, min(claim_deadline) AS nearest
	  FROM u GROUP BY dbid, cid)
	SELECT g.dbid, g.cid, db.public_id, db.alias, c.customer_no, c.name, c.category_name, c.synced_at,
	       (c.mobile_phone_e164 IS NOT NULL OR c.whatsapp_no_e164 IS NOT NULL) AS has_phone,
	       g.dos, g.pts, g.rel_dos, g.rel_pts, to_char(g.oldest, 'YYYY-MM-DD'), to_char(g.nearest, 'YYYY-MM-DD'), g.nearest
	FROM g
	JOIN accurate_databases db ON db.id = g.dbid
	LEFT JOIN accurate_customers c ON c.accurate_database_id = g.dbid AND c.accurate_customer_id = g.cid`

type openMapping struct {
	ID     uuid.UUID `json:"id"`
	Status string    `json:"status"`
}

type unclaimedItem struct {
	Company          admin.CompanyRef `json:"company"`
	CustomerID       int64            `json:"accurate_customer_id"`
	CustomerNo       *string          `json:"customer_no"`
	CustomerName     *string          `json:"customer_name"`
	CustomerCategory *string          `json:"customer_category"`
	CustomerSyncedAt *time.Time       `json:"customer_synced_at"`
	HasPhone         bool             `json:"has_phone"`
	DeliveryOrders   int              `json:"delivery_orders"`
	PotentialPoints  int64            `json:"potential_points"`
	ReleasedDOs      int              `json:"released_delivery_orders"`
	ReleasedPoints   int64            `json:"released_points"`
	OldestTransDate  string           `json:"oldest_trans_date"`
	NearestDeadline  string           `json:"nearest_claim_deadline"`
	OpenMappings     []openMapping    `json:"open_mappings"`
	dbID             int64
	nearest          time.Time
}

type unclaimedFilter struct {
	scope    []int64
	db       *int64
	q        string
	phone    *string
	within   *int
	today    time.Time
	warnDays *int
}

func (s *Service) unclaimedQuery(ctx context.Context, r *http.Request) (*unclaimedFilter, error) {
	p := admin.PrincipalFrom(ctx)
	f := &unclaimedFilter{scope: scopeArg(p), q: strings.TrimSpace(r.URL.Query().Get("q")), today: businessDate(s.now())}
	if n := len([]rune(f.q)); n > 100 {
		return nil, httpx.Fields{"q": "TOO_LONG"}.Err()
	} else if n == 1 {
		return nil, httpx.Fields{"q": "TOO_SHORT"}.Err()
	}
	var err error
	if f.db, err = s.dbQuery(ctx, r); err != nil {
		return nil, err
	}
	if f.phone, err = enumQuery(r, "phone", map[string]bool{"PRESENT": true, "MISSING": true}); err != nil {
		return nil, err
	}
	if v := r.URL.Query().Get("deadline_within_days"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 365 {
			return nil, httpx.Fields{"deadline_within_days": "INVALID"}.Err()
		}
		f.within = &n
	}
	// HD-7: batas peringatan dari konfigurasi. Belum diisi = ringkasan "dekat batas" tidak dihitung.
	var raw json.RawMessage
	err = s.pool.QueryRow(ctx, `SELECT value FROM system_settings WHERE key = 'unclaimed.deadline_warning_days'`).Scan(&raw)
	if err == nil {
		var n int
		if json.Unmarshal(raw, &n) == nil && n > 0 {
			f.warnDays = &n
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	return f, nil
}

// rowFilter: syarat di atas hasil agregat (q, HP, batas). Ringkasan tidak memakainya (dokumen 35 §4.1).
func (f *unclaimedFilter) rowFilter(args []any) (string, []any) {
	conds := []string{"true"}
	add := func(cond string, v any) {
		args = append(args, v)
		conds = append(conds, strings.ReplaceAll(cond, "$?", fmt.Sprintf("$%d", len(args))))
	}
	if f.q != "" {
		add(`(c.customer_no ILIKE $? OR c.name ILIKE $?)`, likeArg(f.q))
	}
	if f.phone != nil {
		cond := `(c.mobile_phone_e164 IS NOT NULL OR c.whatsapp_no_e164 IS NOT NULL)`
		if *f.phone == "MISSING" {
			cond = "NOT " + cond
		}
		conds = append(conds, cond)
	}
	if f.within != nil {
		add(`g.nearest <= $?::date`, f.today.AddDate(0, 0, *f.within).Format(time.DateOnly))
	}
	return strings.Join(conds, " AND "), args
}

func (s *Service) listUnclaimed(ctx context.Context, f *unclaimedFilter, limit, offset int) ([]*unclaimedItem, int, error) {
	where, args := f.rowFilter([]any{f.scope, f.db, f.today.Format(time.DateOnly)})
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM (`+unclaimedAgg+` WHERE `+where+`) x`, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	sql := unclaimedAgg + ` WHERE ` + where + ` ORDER BY g.nearest, g.pts DESC, g.dbid, g.cid`
	if limit > 0 {
		args = append(args, limit, offset)
		sql += fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args))
	}
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*unclaimedItem, error) {
		x := &unclaimedItem{OpenMappings: []openMapping{}}
		return x, row.Scan(&x.dbID, &x.CustomerID, &x.Company.DatabaseID, &x.Company.Name, &x.CustomerNo, &x.CustomerName,
			&x.CustomerCategory, &x.CustomerSyncedAt, &x.HasPhone, &x.DeliveryOrders, &x.PotentialPoints, &x.ReleasedDOs,
			&x.ReleasedPoints, &x.OldestTransDate, &x.NearestDeadline, &x.nearest)
	})
	if err != nil {
		return nil, 0, err
	}
	return items, total, s.attachOpenMappings(ctx, items)
}

// attachOpenMappings: pengajuan yang sedang berjalan untuk customer di halaman ini. Lebih dari satu = konflik.
func (s *Service) attachOpenMappings(ctx context.Context, items []*unclaimedItem) error {
	if len(items) == 0 {
		return nil
	}
	dbs := make([]int64, len(items))
	cids := make([]int64, len(items))
	idx := map[[2]int64]*unclaimedItem{}
	for i, x := range items {
		dbs[i], cids[i] = x.dbID, x.CustomerID
		idx[[2]int64{x.dbID, x.CustomerID}] = x
	}
	rows, err := s.pool.Query(ctx, `SELECT m.accurate_database_id, m.accurate_customer_id, m.public_id, m.status
		FROM membership_customer_mappings m
		JOIN unnest($1::bigint[], $2::bigint[]) k(dbid, cid) ON k.dbid = m.accurate_database_id AND k.cid = m.accurate_customer_id
		WHERE m.status IN ('PENDING_VERIFICATION', 'WAITING_MEMBER_DOCUMENT')
		ORDER BY m.submitted_at, m.id`, dbs, cids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var dbid, cid int64
		var m openMapping
		if err := rows.Scan(&dbid, &cid, &m.ID, &m.Status); err != nil {
			return err
		}
		if x := idx[[2]int64{dbid, cid}]; x != nil {
			x.OpenMappings = append(x.OpenMappings, m)
		}
	}
	return rows.Err()
}

type unclaimedSummary struct {
	Customers                  int   `json:"customers"`
	DeliveryOrders             int   `json:"delivery_orders"`
	PotentialPoints            int64 `json:"potential_points"`
	ReleasedDeliveryOrders     int   `json:"released_delivery_orders"`
	NearDeadlineDays           *int  `json:"near_deadline_days"`
	NearDeadlineCustomers      *int  `json:"near_deadline_customers"`
	NearDeadlineDeliveryOrders *int  `json:"near_deadline_delivery_orders"`
}

func (s *Service) unclaimedSummary(ctx context.Context, f *unclaimedFilter) (*unclaimedSummary, error) {
	out := &unclaimedSummary{NearDeadlineDays: f.warnDays}
	limit := f.today.Format(time.DateOnly)
	if f.warnDays != nil {
		limit = f.today.AddDate(0, 0, *f.warnDays).Format(time.DateOnly)
	}
	var nearC, nearD int
	err := s.pool.QueryRow(ctx, `WITH u AS (`+unclaimedBase+`)
		SELECT count(DISTINCT (dbid, cid)), count(DISTINCT do_id) FILTER (WHERE NOT released),
		       coalesce(sum(target_points) FILTER (WHERE NOT released), 0), count(DISTINCT do_id) FILTER (WHERE released),
		       count(DISTINCT (dbid, cid)) FILTER (WHERE claim_deadline <= $4::date),
		       count(DISTINCT do_id) FILTER (WHERE claim_deadline <= $4::date)
		FROM u`, f.scope, f.db, f.today.Format(time.DateOnly), limit).Scan(&out.Customers, &out.DeliveryOrders, &out.PotentialPoints,
		&out.ReleasedDeliveryOrders, &nearC, &nearD)
	if err != nil {
		return nil, err
	}
	if f.warnDays != nil {
		out.NearDeadlineCustomers, out.NearDeadlineDeliveryOrders = &nearC, &nearD
	}
	return out, nil
}

func (s *Service) handleUnclaimed(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	page, size, err := httpx.Page(r)
	if err != nil {
		return err
	}
	f, err := s.unclaimedQuery(ctx, r)
	if err != nil {
		return err
	}
	items, total, err := s.listUnclaimed(ctx, f, size, (page-1)*size)
	if err != nil {
		return err
	}
	sum, err := s.unclaimedSummary(ctx, f)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, items, map[string]any{"page": page, "page_size": size, "total": total, "summary": sum,
		"today": f.today.Format(time.DateOnly)})
	return nil
}

// exportMaxRows: batas teknis satu file ekspor (bukan data bisnis). Lebih dari ini → 422, admin mempersempit filter.
const exportMaxRows = 50_000

// handleUnclaimedExport: CSV tanpa data kontak (HD-10). Audit ditulis sebelum file dikirim.
func (s *Service) handleUnclaimedExport(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	f, err := s.unclaimedQuery(ctx, r)
	if err != nil {
		return err
	}
	items, total, err := s.listUnclaimed(ctx, f, exportMaxRows+1, 0)
	if err != nil {
		return err
	}
	if total > exportMaxRows {
		return httpx.E(422, "EXPORT_TOO_LARGE", "terlalu banyak baris untuk satu file").With("max_rows", exportMaxRows)
	}
	filters := map[string]any{"q": nilIfEmpty(f.q), "phone": f.phone, "deadline_within_days": f.within}
	if v := r.URL.Query().Get("database_id"); v != "" {
		filters["database_id"] = v
	}
	adminID := admin.PrincipalFrom(ctx).AdminID
	if err := admin.Audit(ctx, s.pool, admin.AuditEntry{ActorType: "ADMIN", ActorID: &adminID,
		Action: "unclaimed.export", EntityType: "unclaimed_export", DBID: f.db,
		After: map[string]any{"filters": filters, "rows": total}}); err != nil {
		return err
	}
	name := "belum-diklaim-" + f.today.Format("20060102") + ".csv"
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(200)
	_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF}) // BOM agar Excel membaca UTF-8
	cw := csv.NewWriter(w)
	cw.Comma = ';'
	_ = cw.Write([]string{"Perusahaan", "No. Pelanggan", "Nama customer", "HP di Accurate", "Faktur belum diklaim", "Potensi poin",
		"Faktur tertua", "Batas klaim terdekat", "Faktur dilepas dari mapping", "Poin dilepas dari mapping", "Pengajuan mapping"})
	for _, x := range items {
		phone := "Kosong"
		if x.HasPhone {
			phone = "Ada"
		}
		_ = cw.Write([]string{csvSafe(x.Company.Name), csvSafe(deref(x.CustomerNo)), csvSafe(deref(x.CustomerName)), phone,
			strconv.Itoa(x.DeliveryOrders), strconv.FormatInt(x.PotentialPoints, 10), x.OldestTransDate, x.NearestDeadline,
			strconv.Itoa(x.ReleasedDOs), strconv.FormatInt(x.ReleasedPoints, 10), mappingText(x.OpenMappings)})
	}
	cw.Flush()
	return nil
}

func mappingText(ms []openMapping) string {
	switch {
	case len(ms) == 0:
		return ""
	case len(ms) > 1:
		return fmt.Sprintf("%d pengajuan (konflik)", len(ms))
	case ms[0].Status == "WAITING_MEMBER_DOCUMENT":
		return "Menunggu dokumen member"
	default:
		return "Menunggu verifikasi"
	}
}

// csvSafe mencegah formula injection saat file dibuka di spreadsheet (nama customer berasal dari Accurate).
func csvSafe(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}

// businessDate: tanggal bisnis hari ini, sama dengan mesin poin (zona server, dokumen 26).
func businessDate(t time.Time) time.Time {
	t = t.In(time.Local)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
