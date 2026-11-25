package programs

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

// Customer dikecualikan (PP-7): tanpa persetujuan kedua, paling cepat besok, alasan wajib, berperiode (MP-7).
// Pengecualian Terjadwal yang dibatalkan (I3b2-9) disimpan sebagai periode kosong: effective_to = effective_from.

type linkedMember struct {
	MembershipNumber string `json:"membership_number"`
	Name             string `json:"name"`
}

type excludedView struct {
	ID            uuid.UUID        `json:"id"`
	Company       admin.CompanyRef `json:"company"`
	CustomerID    int64            `json:"accurate_customer_id"`
	CustomerNo    *string          `json:"customer_no"`
	CustomerName  *string          `json:"customer_name"`
	Reason        string           `json:"reason"`
	EffectiveFrom Date             `json:"effective_from"`
	EffectiveTo   *Date            `json:"effective_to"` // eksklusif; sama dengan effective_from bila dibatalkan
	Status        string           `json:"status"`       // ACTIVE, SCHEDULED, ENDED, CANCELLED
	CreatedBy     *admin.AdminRef  `json:"created_by"`
	CreatedAt     time.Time        `json:"created_at"`
	EndedBy       *admin.AdminRef  `json:"ended_by"`
	EndReason     *string          `json:"end_reason"`
	LinkedMember  *linkedMember    `json:"linked_member"`
}

const excludedSelect = `SELECT x.id, d.public_id, d.alias, x.accurate_customer_id, c.customer_no, c.name, x.reason,
	  x.effective_from, x.effective_to, x.created_by_admin_id, x.created_at, x.ended_by_admin_id, x.end_reason,
	  (SELECT ms.membership_number FROM membership_customer_mappings m JOIN memberships ms ON ms.id = m.membership_id
	    WHERE m.accurate_database_id = x.accurate_database_id AND m.accurate_customer_id = x.accurate_customer_id
	      AND m.status = 'LINKED' LIMIT 1),
	  (SELECT u.name FROM membership_customer_mappings m JOIN memberships ms ON ms.id = m.membership_id
	    JOIN member_users u ON u.id = ms.member_user_id
	    WHERE m.accurate_database_id = x.accurate_database_id AND m.accurate_customer_id = x.accurate_customer_id
	      AND m.status = 'LINKED' LIMIT 1)
	FROM excluded_customers x
	JOIN accurate_databases d ON d.id = x.accurate_database_id
	LEFT JOIN accurate_customers c ON c.accurate_database_id = x.accurate_database_id
	  AND c.accurate_customer_id = x.accurate_customer_id`

func (s *Service) scanExcluded(ctx context.Context, q db.Q, rows pgx.Rows) ([]excludedView, error) {
	type raw struct {
		v              excludedView
		created, ended *int64
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (raw, error) {
		var x raw
		var id, created int64
		var from time.Time
		var to *time.Time
		var mno, mname *string
		err := r.Scan(&id, &x.v.Company.DatabaseID, &x.v.Company.Name, &x.v.CustomerID, &x.v.CustomerNo,
			&x.v.CustomerName, &x.v.Reason, &from, &to, &created, &x.v.CreatedAt, &x.ended, &x.v.EndReason, &mno, &mname)
		x.v.ID, x.v.EffectiveFrom, x.v.EffectiveTo, x.created = s.exIDs.UUID(id), Date{from}, dptr(to), &created
		if mno != nil {
			x.v.LinkedMember = &linkedMember{MembershipNumber: *mno}
			if mname != nil {
				x.v.LinkedMember.Name = *mname
			}
		}
		return x, err
	})
	if err != nil {
		return nil, err
	}
	ids := map[int64]bool{}
	for _, x := range list {
		ids[*x.created] = true
		if x.ended != nil {
			ids[*x.ended] = true
		}
	}
	refs, err := adminRefs(ctx, q, ids)
	if err != nil {
		return nil, err
	}
	today := s.today()
	out := make([]excludedView, 0, len(list))
	for _, x := range list {
		v := x.v
		v.Status = excludedStatus(v.EffectiveFrom.Time, ptrTime(v.EffectiveTo), today)
		if ref, ok := refs[*x.created]; ok {
			v.CreatedBy = &ref
		}
		if x.ended != nil {
			if ref, ok := refs[*x.ended]; ok {
				v.EndedBy = &ref
			}
		}
		out = append(out, v)
	}
	return out, nil
}

// excludedStatus: periode kosong berarti dibatalkan sebelum berlaku (I3b2-9).
func excludedStatus(from time.Time, to *time.Time, today time.Time) string {
	if to != nil && to.Equal(from) {
		return "CANCELLED"
	}
	return periodStatus(from, to, today)
}

func (s *Service) handleListExcluded(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	pr := admin.PrincipalFrom(ctx)
	page, size, err := httpx.Page(r)
	if err != nil {
		return err
	}
	d, err := s.dbParam(ctx, s.pool, r.URL.Query().Get("database_id"), false)
	if err != nil {
		return err
	}
	var dbID *int64
	if d != nil {
		dbID = &d.ID
	}
	status := r.URL.Query().Get("status")
	switch status {
	case "", "ACTIVE", "SCHEDULED", "ENDED", "CANCELLED":
	default:
		return httpx.Fields{"status": "INVALID"}.Err()
	}
	where := ` WHERE ($1::bigint[] IS NULL OR x.accurate_database_id = ANY($1))
		AND ($2::bigint IS NULL OR x.accurate_database_id = $2)
		AND ($3 = '' OR ($3 = 'CANCELLED' AND x.effective_to = x.effective_from)
		  OR ($3 = 'SCHEDULED' AND x.effective_from > $4 AND x.effective_to IS DISTINCT FROM x.effective_from)
		  OR ($3 = 'ENDED' AND x.effective_to IS NOT NULL AND x.effective_to <= $4)
		  OR ($3 = 'ACTIVE' AND x.effective_from <= $4 AND (x.effective_to IS NULL OR x.effective_to > $4)))`
	args := []any{scope(pr), dbID, status, s.today()}
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM excluded_customers x`+where, args...).Scan(&total); err != nil {
		return err
	}
	rows, err := s.pool.Query(ctx, excludedSelect+where+` ORDER BY x.created_at DESC, x.id DESC LIMIT $5 OFFSET $6`,
		append(args, size, (page-1)*size)...)
	if err != nil {
		return err
	}
	out, err := s.scanExcluded(ctx, s.pool, rows)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, httpx.PageMeta{Page: page, PageSize: size, Total: total})
	return nil
}

func (s *Service) excludedByID(ctx context.Context, q db.Q, id int64) (*excludedView, error) {
	rows, err := q.Query(ctx, excludedSelect+` WHERE x.id = $1`, id)
	if err != nil {
		return nil, err
	}
	out, err := s.scanExcluded(ctx, q, rows)
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, httpx.ErrNotFound()
	}
	return &out[0], nil
}

func isExclusionViolation(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23P01"
}

func (s *Service) handleCreateExcluded(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	pr := admin.PrincipalFrom(ctx)
	var in struct {
		DatabaseID         string  `json:"database_id"`
		AccurateCustomerID *int64  `json:"accurate_customer_id"`
		EffectiveFrom      *string `json:"effective_from"`
		Reason             *string `json:"reason"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	var out *excludedView
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		d, err := s.dbParam(ctx, tx, in.DatabaseID, true)
		if err != nil {
			return err
		}
		f := httpx.Fields{}
		reason, code := textCode(in.Reason)
		if code != "" {
			f.Add("reason", code)
		}
		var from *time.Time
		if in.EffectiveFrom == nil {
			f.Add("effective_from", "REQUIRED")
		} else if from = parseDate("effective_from", *in.EffectiveFrom, f); from != nil && from.Before(s.tomorrow()) {
			f.Add("effective_from", "MIN_TOMORROW")
		}
		if in.AccurateCustomerID == nil {
			f.Add("accurate_customer_id", "REQUIRED")
		} else {
			var ok bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM accurate_customers WHERE accurate_database_id = $1
				AND accurate_customer_id = $2)`, d.ID, *in.AccurateCustomerID).Scan(&ok); err != nil {
				return err
			}
			if !ok {
				f.Add("accurate_customer_id", "NOT_FOUND")
			}
		}
		if err := f.Err(); err != nil {
			return err
		}
		sp, err := tx.Begin(ctx)
		if err != nil {
			return err
		}
		var id int64
		err = sp.QueryRow(ctx, `INSERT INTO excluded_customers (accurate_database_id, accurate_customer_id, reason,
			created_by_admin_id, effective_from) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
			d.ID, *in.AccurateCustomerID, reason, pr.AdminID, *from).Scan(&id)
		if err != nil {
			_ = sp.Rollback(ctx)
			if isExclusionViolation(err) {
				return httpx.E(409, "EXCLUSION_OVERLAP", "customer sudah dikecualikan pada periode itu")
			}
			return err
		}
		if err := sp.Commit(ctx); err != nil {
			return err
		}
		if out, err = s.excludedByID(ctx, tx, id); err != nil {
			return err
		}
		return audit(ctx, tx, pr.AdminID, "excluded_customer.create", ExcludedIDLabel, out.ID.String(), &d.ID, nil,
			map[string]any{"accurate_customer_id": *in.AccurateCustomerID, "effective_from": *in.EffectiveFrom,
				"reason": reason})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 201, out, nil)
	return nil
}

func (s *Service) handleEndExcluded(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	pr := admin.PrincipalFrom(ctx)
	pub, err := uuid.Parse(chi.URLParam(r, "excluded_id"))
	if err != nil {
		return httpx.ErrNotFound()
	}
	id, err := s.exIDs.FromUUID(pub)
	if err != nil {
		return httpx.ErrNotFound()
	}
	var in struct {
		EffectiveTo *string `json:"effective_to"`
		Reason      *string `json:"reason"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	var out *excludedView
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var dbID int64
		var from time.Time
		var to *time.Time
		err := tx.QueryRow(ctx, `SELECT accurate_database_id, effective_from, effective_to FROM excluded_customers
			WHERE id = $1 FOR UPDATE`, id).Scan(&dbID, &from, &to)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && !pr.InScope(dbID)) {
			return httpx.ErrNotFound()
		}
		if err != nil {
			return err
		}
		f := httpx.Fields{}
		reason, code := textCode(in.Reason)
		if code != "" {
			f.Add("reason", code)
		}
		var end *time.Time
		if in.EffectiveTo == nil {
			f.Add("effective_to", "REQUIRED")
		} else if end = parseDate("effective_to", *in.EffectiveTo, f); end != nil {
			switch {
			case end.Before(s.tomorrow()):
				f.Add("effective_to", "MIN_TOMORROW")
			case !end.After(from):
				f.Add("effective_to", "BEFORE_START")
			case to != nil && !end.Before(*to):
				f.Add("effective_to", "NOT_EARLIER")
			}
		}
		if to != nil && to.Equal(from) {
			return httpx.E(409, "STATE_CONFLICT", "pengecualian sudah dibatalkan").With("reason", "CANCELLED")
		}
		if err := f.Err(); err != nil {
			return err
		}
		if to != nil && !to.After(s.today()) {
			return httpx.E(409, "STATE_CONFLICT", "pengecualian sudah berakhir")
		}
		if _, err := tx.Exec(ctx, `UPDATE excluded_customers SET effective_to = $2, end_reason = $3, ended_by_admin_id = $4
			WHERE id = $1`, id, *end, reason, pr.AdminID); err != nil {
			return err
		}
		if out, err = s.excludedByID(ctx, tx, id); err != nil {
			return err
		}
		return audit(ctx, tx, pr.AdminID, "excluded_customer.end", ExcludedIDLabel, out.ID.String(), &dbID,
			map[string]any{"effective_to": dptr(to)}, map[string]any{"effective_to": *in.EffectiveTo, "reason": reason})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// handleCancelExcluded: pengecualian yang belum mulai dibatalkan seluruhnya (I3b2-9). Tidak ada DO yang pernah
// dievaluasi dengan pengecualian ini, karena tanggal mulainya masih di depan, jadi tidak perlu hitung ulang.
func (s *Service) handleCancelExcluded(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	pr := admin.PrincipalFrom(ctx)
	pub, err := uuid.Parse(chi.URLParam(r, "excluded_id"))
	if err != nil {
		return httpx.ErrNotFound()
	}
	id, err := s.exIDs.FromUUID(pub)
	if err != nil {
		return httpx.ErrNotFound()
	}
	var in struct {
		Reason *string `json:"reason"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	var out *excludedView
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var dbID int64
		var from time.Time
		var to *time.Time
		err := tx.QueryRow(ctx, `SELECT accurate_database_id, effective_from, effective_to FROM excluded_customers
			WHERE id = $1 FOR UPDATE`, id).Scan(&dbID, &from, &to)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && !pr.InScope(dbID)) {
			return httpx.ErrNotFound()
		}
		if err != nil {
			return err
		}
		reason, code := textCode(in.Reason)
		if code != "" {
			return httpx.Fields{"reason": code}.Err()
		}
		if st := excludedStatus(from, to, s.today()); st != "SCHEDULED" {
			return httpx.E(409, "STATE_CONFLICT", "hanya pengecualian terjadwal yang bisa dibatalkan").With("reason", st)
		}
		if _, err := tx.Exec(ctx, `UPDATE excluded_customers SET effective_to = effective_from, end_reason = $2,
			ended_by_admin_id = $3 WHERE id = $1`, id, reason, pr.AdminID); err != nil {
			return err
		}
		if out, err = s.excludedByID(ctx, tx, id); err != nil {
			return err
		}
		return audit(ctx, tx, pr.AdminID, "excluded_customer.cancel", ExcludedIDLabel, out.ID.String(), &dbID,
			map[string]any{"effective_from": Date{from}, "effective_to": dptr(to)}, map[string]any{"reason": reason})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}
