package integration

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

// Tahap 2 aktivasi database (I3b-3, A-02.7): menyalakan perhitungan poin setelah program berlaku dan produk program
// database itu disetujui. Tanpa persetujuan kedua: keduanya sudah melewati maker-checker.

type readinessStep struct {
	Code     string `json:"code"`
	Done     bool   `json:"done"`
	Blocking bool   `json:"blocking"`
}

type pointsReadiness struct {
	Ready bool            `json:"ready"`
	Steps []readinessStep `json:"steps"`
	// Startable: poin dijeda karena belum diaktifkan (NOT_ACTIVATED atau NO_ELIGIBLE_PRODUCTS).
	Startable bool `json:"startable"`
	// UnevaluatedDOs: DO yang akan dihitung saat poin dinyalakan ("312 DO menunggu dihitung").
	UnevaluatedDOs int64 `json:"unevaluated_delivery_orders"`
}

// pointsReadiness: langkah A-02.7. Semua langkah memblokir.
func (s *Service) pointsReadiness(ctx context.Context, q db.Q, dbID int64) (*pointsReadiness, error) {
	var integration, processing string
	var reason *string
	var items, unevaluated int64
	var program, products bool
	err := q.QueryRow(ctx, `SELECT d.integration_status, d.point_processing_status, d.point_processing_pause_reason,
		  (SELECT count(*) FROM accurate_items i WHERE i.accurate_database_id = d.id),
		  EXISTS (SELECT 1 FROM loyalty_programs p WHERE p.status = 'ACTIVE'),
		  EXISTS (SELECT 1 FROM eligible_products e JOIN loyalty_programs p ON p.id = e.program_id
		    WHERE e.accurate_database_id = d.id AND p.status = 'ACTIVE'),
		  (SELECT count(*) FROM delivery_orders o WHERE o.accurate_database_id = d.id AND o.last_evaluated_at IS NULL
		    AND NOT o.deleted_in_source)
		FROM accurate_databases d WHERE d.id = $1`, dbID).
		Scan(&integration, &processing, &reason, &items, &program, &products, &unevaluated)
	if err != nil {
		return nil, err
	}
	r := &pointsReadiness{UnevaluatedDOs: unevaluated, Steps: []readinessStep{
		{Code: "SYNC_ACTIVE", Done: integration == "ACTIVE", Blocking: true},
		{Code: "MASTER_DATA", Done: items > 0, Blocking: true},
		{Code: "PROGRAM_ACTIVE", Done: program, Blocking: true},
		{Code: "ELIGIBLE_PRODUCTS", Done: products, Blocking: true},
	}}
	r.Ready = true
	for _, st := range r.Steps {
		r.Ready = r.Ready && st.Done
	}
	r.Startable = processing == "PAUSED" && reason != nil &&
		(*reason == "NOT_ACTIVATED" || *reason == "NO_ELIGIBLE_PRODUCTS")
	return r, nil
}

func (s *Service) handlePointsStart(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	if !admin.ValidIdempotencyKey(r.Header.Get("Idempotency-Key")) {
		return httpx.Fields{"Idempotency-Key": "INVALID"}.Err()
	}
	if s.eval == nil {
		return errors.New("mesin poin belum dipasang")
	}
	var out any
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		v, err := s.databaseParam(ctx, tx, r)
		if err != nil {
			return err
		}
		// Kunci baris agar dua klik bersamaan tidak mengantrekan dua kali.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM accurate_databases WHERE id = $1 FOR UPDATE`, v.internalID); err != nil {
			return err
		}
		rd, err := s.pointsReadiness(ctx, tx, v.internalID)
		if err != nil {
			return err
		}
		if !rd.Startable {
			return httpx.E(409, "STATE_CONFLICT", "perhitungan poin tidak menunggu aktivasi").
				With("point_processing_status", v.PointProcessingStatus)
		}
		if !rd.Ready {
			return httpx.E(422, "NOT_READY", "database belum siap menghitung poin").With("steps", rd.Steps)
		}
		if _, err := tx.Exec(ctx, `UPDATE accurate_databases SET point_processing_status = 'RUNNING',
			point_processing_pause_reason = NULL WHERE id = $1`, v.internalID); err != nil {
			return err
		}
		// I3b-8: retur tanpa referensi yang tertahan selama poin dijeda diperiksa ulang dengan produk program sekarang
		// (aturan yang sama dengan returnReview di sinkron).
		closed, err := tx.Exec(ctx, `UPDATE sales_returns r SET review_status = 'NOT_REQUIRED', review_since = NULL
			WHERE r.accurate_database_id = $1 AND r.review_status = 'PENDING_REVIEW' AND r.delivery_order_id IS NULL
			  AND r.linked_delivery_order_id IS NULL AND NOT r.deleted_in_source
			  AND NOT EXISTS (SELECT 1 FROM sales_return_lines l JOIN eligible_products e
			      ON e.accurate_database_id = r.accurate_database_id AND e.accurate_item_id = l.accurate_item_id
			    JOIN loyalty_programs pg ON pg.id = e.program_id
			    WHERE l.sales_return_id = r.id AND pg.status IN ('ACTIVE', 'ENDED') AND e.effective_from <= r.trans_date)`,
			v.internalID)
		if err != nil {
			return err
		}
		if err := s.eval.QueueBatch(ctx, tx, v.internalID); err != nil {
			return err
		}
		if err := admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID,
			Action: "accurate_database.points_start", EntityType: entityDatabase, EntityID: v.ID.String(), DBID: &v.internalID,
			Before: map[string]any{"point_processing_status": v.PointProcessingStatus, "pause_reason": v.PauseReason},
			After: map[string]any{"point_processing_status": "RUNNING", "unevaluated_delivery_orders": rd.UnevaluatedDOs,
				"returns_closed": closed.RowsAffected()}}); err != nil {
			return err
		}
		fresh, err := s.databaseParam(ctx, tx, r)
		if err != nil {
			return err
		}
		out = fresh
		return nil
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}
