package dashboard

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"egafood-membership/backend/internal/membercat"
	"egafood-membership/backend/internal/platform/httpx"
)

// Grafik A-01 (dokumen 16 §3.3): selalu per bulan, 6 bulan terakhir, bulan berjalan ditandai partial.
var charts = map[string]bool{"MEMBER_GROWTH": true, "MONTHLY_TRANSACTIONS": true, "COUNTED_SALES": true,
	"POINT_DISTRIBUTION": true, "REDEMPTION_TREND": true, "COMPANY_PERFORMANCE": true}

type chartMonth struct {
	Month       string  `json:"month"`
	Partial     bool    `json:"partial"`
	ThroughDate *string `json:"through_date"`
}

type chartSeries struct {
	Key    string  `json:"key"`
	Label  *string `json:"label"`
	Values []any   `json:"values"`
}

type chartData struct {
	Chart  string        `json:"chart"`
	Months []chartMonth  `json:"months"`
	Series []chartSeries `json:"series"`
}

const nMonths = 6

func (s *Service) handleChart(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	name := chi.URLParam(r, "chart")
	if !charts[name] {
		return httpx.ErrNotFound()
	}
	sc, err := s.scopeOf(ctx, r)
	if err != nil {
		return err
	}
	today := day(s.now())
	start := time.Date(today.Year(), today.Month()-nMonths+1, 1, 0, 0, 0, 0, time.Local)
	ts := make([]time.Time, nMonths+1) // batas bulan [ts[i], ts[i+1])
	ds := make([]string, nMonths+1)
	for i := range ts {
		ts[i] = start.AddDate(0, i, 0)
		ds[i] = ts[i].Format(dateFmt)
	}
	out := &chartData{Chart: name, Series: []chartSeries{}}
	for i := 0; i < nMonths; i++ {
		m := chartMonth{Month: ts[i].Format("2006-01")}
		if i == nMonths-1 {
			t := today.Format(dateFmt)
			m.Partial, m.ThroughDate = true, &t
		}
		out.Months = append(out.Months, m)
	}
	b := bucketQ{s: s, ctx: ctx}
	ids := sc.ids
	switch name {
	case "MEMBER_GROWTH":
		// Member baru per bulan per kategori; cakupan terbatas = member yang terhubung ke database dalam cakupan.
		v, err := b.run(`SELECT ms.category, width_bucket(ms.joined_at, $2::timestamptz[]), count(*)::text
			FROM memberships ms JOIN member_users u ON u.id = ms.member_user_id
			WHERE u.deactivated_at IS NULL AND ms.joined_at >= $3 AND ms.joined_at < $4
			  AND ($1::bigint[] IS NULL OR EXISTS (SELECT 1 FROM membership_customer_mappings mm
			    WHERE mm.membership_id = ms.id AND mm.status = 'LINKED' AND mm.accurate_database_id = ANY($1)))
			GROUP BY 1, 2`, ids, ts, ts[0], ts[nMonths])
		if err != nil {
			return err
		}
		cats, err := membercat.List(ctx, s.pool)
		if err != nil {
			return err
		}
		out.Series = v.series(false, membercat.Codes(cats, false)...)
		for i := range out.Series {
			name := membercat.Names(cats)[out.Series[i].Key]
			out.Series[i].Label = &name
		}
	case "MONTHLY_TRANSACTIONS", "COUNTED_SALES":
		val, key := "count(*)::text", "DELIVERY_ORDERS"
		if name == "COUNTED_SALES" {
			val, key = "sum(d.total_eligible_amount)::numeric(18,2)::text", "COUNTED_AMOUNT"
		}
		v, err := b.run(`SELECT '`+key+`', width_bucket(d.trans_date, $2::date[]), `+val+`
			FROM delivery_orders d WHERE `+countedDO+` AND d.trans_date >= $3::date AND d.trans_date < $4::date
			GROUP BY 1, 2`, ids, ds, ds[0], ds[nMonths])
		if err != nil {
			return err
		}
		out.Series = v.series(name == "COUNTED_SALES", key)
	case "POINT_DISTRIBUTION":
		// Diterbitkan (EARNING, bulan DO), ditukar (disetujui, tidak dikembalikan), dibatalkan (REVERSAL otomatis).
		redeemed := `SELECT 'REDEEMED', width_bucket(r.approved_at, $2::timestamptz[]), sum(r.points_used)::text
			FROM redemptions r WHERE $1::bigint[] IS NULL AND r.approved_at >= $5 AND r.approved_at < $6 AND ` + notRefunded + `
			GROUP BY 1, 2`
		if !sc.all() {
			redeemed = `SELECT 'REDEEMED', width_bucket(r.approved_at, $2::timestamptz[]), sum(c.points)::text
				FROM redemptions r JOIN point_ledger l ON l.redemption_id = r.id AND l.entry_type = 'REDEMPTION'
				JOIN point_lot_consumptions c ON c.ledger_id = l.id JOIN point_lots lt ON lt.id = c.lot_id
				WHERE r.approved_at >= $5 AND r.approved_at < $6 AND ` + notRefunded + ` AND lt.accurate_database_id = ANY($1)
				GROUP BY 1, 2`
		}
		v, err := b.run(`SELECT 'ISSUED', width_bucket(d.trans_date, $3::date[]), sum(l.points)::text
			FROM point_ledger l JOIN delivery_orders d ON d.id = l.delivery_order_id
			WHERE l.entry_type = 'EARNING' AND d.trans_date >= $4::date AND d.trans_date < $7::date
			  AND ($1::bigint[] IS NULL OR l.accurate_database_id = ANY($1)) GROUP BY 1, 2
			UNION ALL `+redeemed+`
			UNION ALL
			SELECT 'CANCELLED', width_bucket(l.created_at, $2::timestamptz[]), (-sum(l.points))::text
			FROM point_ledger l WHERE l.entry_type = 'REVERSAL' AND l.created_at >= $5 AND l.created_at < $6
			  AND ($1::bigint[] IS NULL OR l.accurate_database_id = ANY($1)) GROUP BY 1, 2`,
			ids, ts, ds, ds[0], ts[0], ts[nMonths], ds[nMonths])
		if err != nil {
			return err
		}
		out.Series = v.series(false, "ISSUED", "REDEEMED", "CANCELLED")
	case "REDEMPTION_TREND":
		// Pengajuan per bulan per status, dikelompokkan tiga: berjalan, selesai, ditolak/batal. Tanpa data scope.
		v, err := b.run(`SELECT CASE WHEN status = 'COMPLETED' THEN 'COMPLETED'
			    WHEN status IN ('REJECTED', 'CANCELLED') THEN 'REJECTED_CANCELLED' ELSE 'IN_PROGRESS' END,
			  width_bucket(requested_at, $1::timestamptz[]), count(*)::text
			FROM redemptions WHERE requested_at >= $2 AND requested_at < $3 GROUP BY 1, 2`, ts, ts[0], ts[nMonths])
		if err != nil {
			return err
		}
		out.Series = v.series(false, "IN_PROGRESS", "COMPLETED", "REJECTED_CANCELLED")
	case "COMPANY_PERFORMANCE":
		// Poin terbit per bulan per perusahaan (database aktif atau yang punya poin), urut total terbesar.
		v, err := b.run(`SELECT d.public_id::text, width_bucket(o.trans_date, $2::date[]), sum(l.points)::text
			FROM point_ledger l JOIN delivery_orders o ON o.id = l.delivery_order_id
			JOIN accurate_databases d ON d.id = l.accurate_database_id
			WHERE l.entry_type = 'EARNING' AND o.trans_date >= $3::date AND o.trans_date < $4::date
			  AND ($1::bigint[] IS NULL OR d.id = ANY($1)) GROUP BY 1, 2`, ids, ds, ds[0], ds[nMonths])
		if err != nil {
			return err
		}
		dbs, err := s.databases(ctx, ids)
		if err != nil {
			return err
		}
		type tot struct {
			s chartSeries
			n int64
		}
		var list []tot
		for _, d := range dbs {
			key := d.pub.String()
			if !d.active && v[key] == nil {
				continue
			}
			label := d.alias
			ser := v.series(false, key)[0]
			ser.Label = &label
			var n int64
			for _, x := range ser.Values {
				n += x.(int64)
			}
			list = append(list, tot{ser, n})
		}
		sort.SliceStable(list, func(i, j int) bool { return list[i].n > list[j].n })
		for _, t := range list {
			out.Series = append(out.Series, t.s)
		}
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// bucketQ menjalankan kueri (kunci, nomor bulan 1..6, nilai teks) dan mengumpulkannya per kunci.
type bucketQ struct {
	s   *Service
	ctx context.Context
}

type buckets map[string][]string

func (b bucketQ) run(sql string, args ...any) (buckets, error) {
	rows, err := b.s.pool.Query(b.ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := buckets{}
	for rows.Next() {
		var k, v string
		var i int
		if err := rows.Scan(&k, &i, &v); err != nil {
			return nil, err
		}
		if i < 1 || i > nMonths {
			continue
		}
		if out[k] == nil {
			out[k] = make([]string, nMonths)
		}
		out[k][i-1] = v
	}
	return out, rows.Err()
}

// series: seri dalam urutan tetap; bulan tanpa data = 0. money = nilai Rupiah sebagai string desimal.
func (v buckets) series(money bool, keys ...string) []chartSeries {
	out := make([]chartSeries, 0, len(keys))
	for _, k := range keys {
		vals := make([]any, nMonths)
		for i := range vals {
			raw := ""
			if v[k] != nil {
				raw = v[k][i]
			}
			if money {
				if raw == "" {
					raw = "0.00"
				}
				vals[i] = raw
				continue
			}
			n, _ := strconv.ParseInt(raw, 10, 64)
			vals[i] = n
		}
		out = append(out, chartSeries{Key: k, Values: vals})
	}
	return out
}
