package adminview

// Ringkasan member (dokumen 51 KM-2, Q-1): per member kategori, revenue dalam periode, dan poin.
// Revenue = jumlah nilai neto semua baris faktur (revisi terakhir) milik customer Accurate yang terhubung ke member,
// tanggal faktur dalam periode, faktur tidak dihapus di Accurate dan tidak diabaikan. Nilai produk program
// (total_eligible_amount, dasar poin) ikut dikirim sebagai pembanding. Poin terkumpul = total poin yang pernah
// diperoleh (lifetime_earned), sama dengan "Total diperoleh" di detail member. Data scope admin berlaku.

import (
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/membercat"
	"egafood-membership/backend/internal/platform/httpx"
)

var summarySorts = map[string]string{
	"revenue_desc": `revenue DESC, t.name, t.id`,
	"points_desc":  `t.earned DESC, t.name, t.id`,
	"name":         `t.name, t.id`,
	"category":     `(SELECT c.sort_order FROM member_categories c WHERE c.code = t.category), t.name, t.id`,
}

var summarySortKeys = []string{"revenue_desc", "points_desc", "name", "category"}

// summaryCTE: $1 data scope, $2 teks cari, $3 digit cari, $4 kategori (NULL = semua), $5 dari, $6 sampai (inklusif).
const summaryCTE = `WITH t AS (
	  SELECT ms.id, u.public_id, ms.membership_number, u.name, ms.company_name, ms.category,
	    COALESCE(b.lifetime_earned, 0) AS earned, COALESCE(b.available, 0) AS available
	  FROM member_users u JOIN memberships ms ON ms.member_user_id = u.id
	  LEFT JOIN point_balances b ON b.membership_id = ms.id AND b.point_type = 'REWARD'
	  WHERE u.anonymized_at IS NULL AND ` + memberScope + `
	    AND ($2 = '' OR u.name ILIKE '%' || $2 || '%' OR ms.membership_number ILIKE '%' || $2 || '%'
	         OR ms.company_name ILIKE '%' || $2 || '%' OR (length($3) >= 4 AND u.phone_e164 LIKE '%' || $3 || '%'))
	    AND ($4::text IS NULL OR ms.category = $4)
	), rev AS (
	  SELECT mm.membership_id, sum(x.net) AS revenue, sum(COALESCE(d.total_eligible_amount, 0)) AS counted,
	    count(*) AS invoices
	  FROM membership_customer_mappings mm
	  JOIN delivery_orders d ON d.accurate_database_id = mm.accurate_database_id
	    AND d.accurate_customer_id = mm.accurate_customer_id
	  CROSS JOIN LATERAL (SELECT COALESCE(sum(l.net_amount), 0) AS net
	    FROM delivery_order_revisions rv JOIN delivery_order_lines l ON l.revision_id = rv.id
	    WHERE rv.delivery_order_id = d.id AND rv.revision_no = d.current_revision_no) x
	  WHERE mm.status = 'LINKED' AND ($1::bigint[] IS NULL OR mm.accurate_database_id = ANY($1))
	    AND mm.membership_id IN (SELECT id FROM t)
	    AND NOT d.deleted_in_source AND d.processing_status <> 'IGNORED'
	    AND d.trans_date >= $5::date AND d.trans_date <= $6::date
	  GROUP BY mm.membership_id
	) `

type summaryRow struct {
	ID        uuid.UUID `json:"id"`
	Number    string    `json:"membership_number"`
	Name      string    `json:"name"`
	Company   *string   `json:"company_name"`
	Category  string    `json:"category"`
	Revenue   string    `json:"revenue"`
	Counted   string    `json:"counted_amount"`
	Invoices  int       `json:"invoice_count"`
	Earned    int64     `json:"points_earned"`
	Available int64     `json:"points_available"`
}

type summaryCat struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Active  bool   `json:"is_active"`
	Members int    `json:"member_count"`
	Revenue string `json:"revenue"`
	Earned  int64  `json:"points_earned"`
}

// summaryPeriod: from/to "YYYY-MM-DD"; bawaan awal tahun berjalan sampai hari ini (zona server).
func summaryPeriod(r *http.Request, now time.Time) (time.Time, time.Time, error) {
	to := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	from := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())
	f := httpx.Fields{}
	for k, dst := range map[string]*time.Time{"from": &from, "to": &to} {
		if v := strings.TrimSpace(r.URL.Query().Get(k)); v != "" {
			d, err := time.ParseInLocation(time.DateOnly, v, now.Location())
			if err != nil {
				f.Add(k, "INVALID")
				continue
			}
			*dst = d
		}
	}
	if err := f.Err(); err != nil {
		return from, to, err
	}
	if to.Before(from) {
		return from, to, httpx.Fields{"to": "BEFORE_FROM"}.Err()
	}
	return from, to, nil
}

func (s *Service) handleMemberSummary(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	page, size, err := httpx.Page(r)
	if err != nil {
		return err
	}
	q, err := searchText(r)
	if err != nil {
		return err
	}
	cats, err := membercat.List(ctx, s.pool)
	if err != nil {
		return err
	}
	category, err := oneOf(r, "category", membercat.Codes(cats, false)...)
	if err != nil {
		return err
	}
	sortKey, err := oneOf(r, "sort", summarySortKeys...)
	if err != nil {
		return err
	}
	order := summarySorts["revenue_desc"]
	if sortKey != nil {
		order = summarySorts[*sortKey]
	}
	from, to, err := summaryPeriod(r, time.Now())
	if err != nil {
		return err
	}
	digits := strings.Map(func(c rune) rune {
		if c >= '0' && c <= '9' {
			return c
		}
		return -1
	}, q)
	fromS, toS := from.Format(time.DateOnly), to.Format(time.DateOnly)
	args := []any{scopeIDs(ctx), q, digits, category, fromS, toS}

	var total int
	var totRevenue, totCounted string
	var totEarned int64
	if err := s.pool.QueryRow(ctx, summaryCTE+`SELECT count(*)::int,
		  COALESCE(sum(rev.revenue), 0)::numeric(18,2)::text, COALESCE(sum(rev.counted), 0)::numeric(18,2)::text,
		  COALESCE(sum(t.earned), 0)::bigint
		FROM t LEFT JOIN rev ON rev.membership_id = t.id`, args...).Scan(&total, &totRevenue, &totCounted, &totEarned); err != nil {
		return err
	}
	rows, err := s.pool.Query(ctx, summaryCTE+`SELECT t.public_id, t.membership_number, t.name, t.company_name, t.category,
		  COALESCE(rev.revenue, 0)::numeric(18,2)::text, COALESCE(rev.counted, 0)::numeric(18,2)::text,
		  COALESCE(rev.invoices, 0)::int, t.earned, t.available, COALESCE(rev.revenue, 0) AS revenue
		FROM t LEFT JOIN rev ON rev.membership_id = t.id
		ORDER BY `+order+` LIMIT $7 OFFSET $8`, append(args, size, (page-1)*size)...)
	if err != nil {
		return err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (summaryRow, error) {
		var x summaryRow
		var sortRevenue any
		err := r.Scan(&x.ID, &x.Number, &x.Name, &x.Company, &x.Category, &x.Revenue, &x.Counted, &x.Invoices,
			&x.Earned, &x.Available, &sortRevenue)
		return x, err
	})
	if err != nil {
		return err
	}
	if out == nil {
		out = []summaryRow{}
	}

	// Kartu per kategori: periode dan pencarian sama, tanpa saringan kategori.
	byCat := map[string]*summaryCat{}
	list := make([]summaryCat, 0, len(cats))
	for _, c := range cats {
		list = append(list, summaryCat{Code: c.Code, Name: c.Name, Active: c.Active, Revenue: "0.00"})
	}
	for i := range list {
		byCat[list[i].Code] = &list[i]
	}
	crow, err := s.pool.Query(ctx, summaryCTE+`SELECT t.category, count(*)::int,
		  COALESCE(sum(rev.revenue), 0)::numeric(18,2)::text, COALESCE(sum(t.earned), 0)::bigint
		FROM t LEFT JOIN rev ON rev.membership_id = t.id GROUP BY t.category`,
		scopeIDs(ctx), q, digits, nil, fromS, toS)
	if err != nil {
		return err
	}
	for crow.Next() {
		var code, revenue string
		var n int
		var earned int64
		if err := crow.Scan(&code, &n, &revenue, &earned); err != nil {
			crow.Close()
			return err
		}
		if c := byCat[code]; c != nil {
			c.Members, c.Revenue, c.Earned = n, revenue, earned
		}
	}
	crow.Close()
	if err := crow.Err(); err != nil {
		return err
	}
	// Kategori nonaktif tanpa member tidak perlu kartu.
	cards := make([]summaryCat, 0, len(list))
	for _, c := range list {
		if c.Active || c.Members > 0 {
			cards = append(cards, c)
		}
	}

	httpx.Data(w, 200, out, map[string]any{"page": page, "page_size": size, "total": total,
		"period":     map[string]string{"from": fromS, "to": toS},
		"totals":     map[string]any{"members": total, "revenue": totRevenue, "counted_amount": totCounted, "points_earned": totEarned},
		"categories": cards})
	return nil
}
