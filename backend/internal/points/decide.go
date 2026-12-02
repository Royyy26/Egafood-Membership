package points

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// decision: state accrual hasil evaluasi (§3.6).
type decision struct {
	state         string
	holdReason    *string
	eligibleSince *time.Time
	activatedAt   *time.Time
	claimDeadline *time.Time
}

func (s *Service) decideState(ctx context.Context, tx pgx.Tx, d doRow, prog *program, acc *accrualRow, o *owner, target int64,
	zero, dbActive bool, sameDate bool, now time.Time) (*decision, error) {
	dc := &decision{}
	if acc != nil {
		dc.eligibleSince, dc.activatedAt, dc.claimDeadline = acc.eligibleSince, acc.activatedAt, acc.claimDeadline
		if acc.state == "EXPIRED_UNCLAIMED" {
			dc.state = acc.state // lewat tenggat klaim: tidak berubah lagi
			return dc, nil
		}
	}
	if zero || target == 0 {
		dc.state, dc.eligibleSince = "REVERSED", nil
		return dc, nil
	}
	if o.member == nil {
		dc.state, dc.eligibleSince = "UNCLAIMED", nil
		if acc == nil || acc.state != "UNCLAIMED" || acc.claimDeadline == nil || !sameDate {
			dc.claimDeadline = ptr(ClaimDeadline(d.transDate, prog.claimWindowDays))
		}
		return dc, nil
	}
	sameOwner := acc != nil && acc.membershipID != nil && *acc.membershipID == *o.member
	prevAvail := sameOwner && isAvailable(acc.state)
	keep := func() {
		// Perubahan target setelah aktivasi → ADJUSTED (dokumen 19 §2.1 "Dikoreksi").
		if acc.state == "ADJUSTED" || target != acc.target {
			dc.state = "ADJUSTED"
		} else {
			dc.state = "AVAILABLE"
		}
	}
	basis, err := s.basisMet(ctx, tx, d, prog, acc)
	if err != nil {
		return nil, err
	}
	switch {
	case !dbActive && prevAvail: // RDB-5: yang sudah siap ditukar tetap siap ditukar
		keep()
	case !dbActive:
		dc.state, dc.holdReason, dc.eligibleSince = "ON_HOLD", ptr("DATABASE_DEACTIVATED"), nil
	case prevAvail && basis:
		keep()
	case prevAvail: // basis aktivasi tidak terpenuhi lagi (EC-D7, B6.3)
		dc.state, dc.eligibleSince = "PENDING", nil
	case !(o.verified && o.linked && basis):
		dc.state, dc.eligibleSince = "PENDING", nil
	default:
		if dc.eligibleSince == nil || !sameOwner {
			dc.eligibleSince = ptr(now)
		}
		// Masa tunggu (OBD-13c): activation_eligible_since + redemption_hold_days ≤ sekarang.
		if dc.eligibleSince.AddDate(0, 0, prog.holdDays).After(now) {
			dc.state = "PENDING"
		} else {
			dc.state = "AVAILABLE"
			if dc.activatedAt == nil {
				dc.activatedAt = ptr(now)
			}
		}
	}
	return dc, nil
}

// basisMet: syarat basis aktivasi program (§3.6 tabel butir 3).
func (s *Service) basisMet(ctx context.Context, tx pgx.Tx, d doRow, prog *program, acc *accrualRow) (bool, error) {
	switch prog.basis {
	case "MANUAL":
		return acc != nil && acc.manuallyValidated != nil, nil
	case "INVOICE_ISSUED", "INVOICE_PAID":
	default:
		return false, nil
	}
	if d.status == nil || *d.status != statusInvoiced {
		return false, nil
	}
	rows, err := tx.Query(ctx, `SELECT i.deleted_in_source, i.is_paid FROM sales_invoices i
		WHERE EXISTS (SELECT 1 FROM sales_invoice_lines l WHERE l.sales_invoice_id = i.id AND l.delivery_order_id = $1)`, d.id)
	if err != nil {
		return false, err
	}
	type inv struct {
		deleted bool
		paid    *bool
	}
	invs, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (inv, error) {
		var v inv
		return v, r.Scan(&v.deleted, &v.paid)
	})
	if err != nil {
		return false, err
	}
	for _, i := range invs {
		if i.deleted {
			return false, nil
		}
	}
	if prog.basis == "INVOICE_ISSUED" {
		return true, nil
	}
	if len(invs) == 0 {
		return false, nil
	}
	for _, i := range invs {
		if i.paid == nil || !*i.paid { // P-12: kosong dianggap belum lunas
			return false, nil
		}
	}
	return true, nil
}

func lotExpiry(prog *program, now time.Time) *time.Time {
	if prog == nil || prog.expiryPolicy != "MONTHS_FROM_ACTIVATION" || prog.expiryMonths == nil {
		return nil
	}
	return ptr(now.AddDate(0, *prog.expiryMonths, 0))
}

func deref(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

// post: §4.2 bagian posting dan penyimpanan accrual.
func (s *Service) post(ctx context.Context, tx pgx.Tx, d doRow, prog *program, acc *accrualRow, o *owner, rule *ruleVersion,
	dc *decision, target int64, amount *Amount, related *string, now time.Time) ([]Row, error) {
	b := newBook(tx, now)
	var oldOwner *int64
	if acc != nil {
		oldOwner = acc.membershipID
	}
	newOwner := o.member
	if dc.state == "UNCLAIMED" || dc.state == "EXPIRED_UNCLAIMED" {
		newOwner = nil
	}
	if err := b.lockMembers(ctx, deref(oldOwner), deref(newOwner)); err != nil {
		return nil, err
	}
	eligible := "0"
	if amount != nil && len(amount.Issues) == 0 && target > 0 {
		eligible = Dec2(amount.Final)
	}
	var ruleID *int64
	if rule != nil {
		ruleID = &rule.id
	} else if acc != nil {
		ruleID = acc.ruleVersionID
	}
	prevState := ""
	var prevTarget int64
	if acc == nil {
		var id int64
		if err := tx.QueryRow(ctx, `INSERT INTO point_accruals (public_id, delivery_order_id, program_id, accurate_database_id,
			  membership_id, mapping_id, rule_version_id, value_source, eligible_amount, target_points, state, hold_reason,
			  claim_deadline, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9::numeric, 0, $10, $11, $12, $13, $13) RETURNING id`,
			uuid.New(), d.id, prog.id, d.dbID, newOwner, o.mappingID, ruleID, prog.valueSource, eligible, dc.state,
			dc.holdReason, dc.claimDeadline, now).Scan(&id); err != nil {
			return nil, err
		}
		acc = &accrualRow{id: id, programID: prog.id, state: dc.state}
	} else {
		locked, err := scanAccrual(tx.QueryRow(ctx, `SELECT `+accrualCols+` FROM point_accruals WHERE id = $1 FOR UPDATE`, acc.id))
		if err != nil {
			return nil, err
		}
		acc = locked
		prevState = locked.state
		prevTarget = locked.target
	}
	ref := accRef{id: acc.id, doID: d.id, dbID: d.dbID}
	st := &step{accrualID: acc.id, evalNo: acc.evalNo + 1, seq: 1, related: related, expiresAt: lotExpiry(prog, now)}
	// EC-C5: pemilik berganti → target 0 di pemilik lama dalam transaksi yang sama.
	if oldOwner != nil && (newOwner == nil || *newOwner != *oldOwner) {
		old := &owned{ref: ref, member: *oldOwner, absorbed: acc.absorbed, ever: true}
		if err := b.postTarget(ctx, old, 0, "REVERSED", st); err != nil {
			return nil, err
		}
	}
	var c counters
	var absorbed int64
	if newOwner != nil {
		on := &owned{ref: ref, member: *newOwner}
		if oldOwner != nil && *oldOwner == *newOwner {
			on.absorbed = acc.absorbed
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM point_ledger WHERE point_accrual_id = $1
				AND membership_id = $2 AND source_type = 'ACCRUAL')`, acc.id, *newOwner).Scan(&on.ever); err != nil {
				return nil, err
			}
		}
		if err := b.postTarget(ctx, on, target, dc.state, st); err != nil {
			return nil, err
		}
		cc, err := b.counters(ctx, acc.id, *newOwner)
		if err != nil {
			return nil, err
		}
		c, absorbed = *cc, on.absorbed
	}
	evalNo := acc.evalNo
	if st.rows > 0 {
		evalNo = st.evalNo // evaluasi tanpa posting tidak memakai nomor (§4.2)
	}
	if err := b.flush(ctx); err != nil {
		return nil, err
	}
	if err := b.syncOthers(ctx, acc.id); err != nil {
		return nil, err
	}
	membership := newOwner
	mapping := o.mappingID
	if dc.state == "REVERSED" && newOwner == nil {
		membership, mapping = oldOwner, acc.mappingID
		if oldOwner != nil {
			c, absorbed = counters{}, 0 // target 0 sudah diposting ke pemilik lama
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE point_accruals SET membership_id = $2, mapping_id = $3, rule_version_id = $4,
		  eligible_amount = $5::numeric, target_points = $6, posted_pending = $7, posted_available = $8, posted_debt = $9,
		  posted_absorbed = $10, state = $11, hold_reason = $12, claim_deadline = $13, activated_at = $14,
		  activation_eligible_since = $15, evaluation_no = $16, last_processed_revision_no = $17, updated_at = $18
		WHERE id = $1`, acc.id, membership, mapping, ruleID, eligible, target, c.p, c.a, c.d, absorbed, dc.state,
		dc.holdReason, dc.claimDeadline, dc.activatedAt, dc.eligibleSince, evalNo, d.revisionNo, now); err != nil {
		return nil, err
	}
	// Notifikasi "poin siap ditukar" (I-6a, dokumen 41 §2): sekali saat accrual pertama kali menjadi AVAILABLE.
	if newOwner != nil && target > 0 && dc.state == "AVAILABLE" && prevState != "AVAILABLE" && prevState != "ADJUSTED" {
		if _, err := tx.Exec(ctx, `INSERT INTO outbox_events (event_type, aggregate_type, aggregate_id, payload, created_at)
			SELECT 'points.available', 'point_accrual', a.id, jsonb_build_object('transaction_id', a.public_id,
			  'do_number', d.do_number, 'company', db.alias, 'points', a.target_points), $2
			FROM point_accruals a JOIN delivery_orders d ON d.id = a.delivery_order_id
			JOIN accurate_databases db ON db.id = a.accurate_database_id WHERE a.id = $1`, acc.id, now); err != nil {
			return nil, err
		}
	}
	// Notifikasi poin berkurang atau dibatalkan (F-4, dokumen 47): pemilik yang sama, atau DO dibatalkan seluruhnya.
	// Pergantian pemilik karena mapping dicabut sudah dikabarkan lewat notifikasi pencabutan.
	sameOwner := oldOwner != nil && newOwner != nil && *oldOwner == *newOwner
	reversed := oldOwner != nil && newOwner == nil && dc.state == "REVERSED"
	if (sameOwner || reversed) && prevTarget > 0 && target < prevTarget && prevState != "UNCLAIMED" {
		if _, err := tx.Exec(ctx, `INSERT INTO outbox_events (event_type, aggregate_type, aggregate_id, payload, created_at)
			SELECT 'points.reduced', 'point_accrual', a.id, jsonb_build_object('transaction_id', a.public_id,
			  'do_number', d.do_number, 'company', db.alias, 'points_before', $2::bigint, 'points', $3::bigint), $4
			FROM point_accruals a JOIN delivery_orders d ON d.id = a.delivery_order_id
			JOIN accurate_databases db ON db.id = a.accurate_database_id WHERE a.id = $1`,
			acc.id, prevTarget, target, now); err != nil {
			return nil, err
		}
	}
	return b.rows, nil
}

// saveEvaluation menyimpan hasil V1–V10 ke DO dan kolom hasil hitung baris (MP-2).
func (s *Service) saveEvaluation(ctx context.Context, tx pgx.Tx, d doRow, ev *Evaluation, amount *Amount, revID int64,
	now time.Time) error {
	var gross, eligible *string
	if amount != nil && len(amount.Issues) == 0 && revID != 0 {
		for _, l := range amount.Lines {
			if _, err := tx.Exec(ctx, `UPDATE delivery_order_lines SET gross_amount = $3::numeric, net_amount = $4::numeric,
				header_disc_alloc = $5::numeric, is_eligible = $6, eligible_amount = $7::numeric
				WHERE revision_id = $1 AND line_no = $2`, revID, l.No, Dec2(l.Gross), Dec2(l.Net), Dec2(l.Alloc),
				l.IsEligible, Dec2(l.Eligible)); err != nil {
				return err
			}
		}
		gross, eligible = ptr(Dec2(amount.Gross)), ptr(Dec2(amount.Final))
	}
	status, reason := "OK", (*string)(nil)
	if ev.Outcome == OutcomeNeedsReview {
		status, reason = "NEEDS_REVIEW", ptr(ev.Issues[0].Code)
	}
	raw, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	// review_since: awal kasus di antrean Perlu ditinjau (urutan terlama dulu). Kasus yang selesai sendiri dicatat
	// review_resolved_* untuk filter Selesai di A-15 (dokumen 27 §3 butir 15).
	_, err = tx.Exec(ctx, `UPDATE delivery_orders SET processing_status = $2, review_reason = $3, last_evaluation = $4,
		  last_evaluated_at = $5, total_gross = COALESCE($6::numeric, total_gross),
		  total_eligible_amount = COALESCE($7::numeric, total_eligible_amount),
		  review_since = CASE WHEN $2 = 'NEEDS_REVIEW' THEN COALESCE(review_since, $5) END,
		  review_resolved_at = CASE WHEN $2 <> 'NEEDS_REVIEW' AND processing_status = 'NEEDS_REVIEW' THEN $5
		                            ELSE review_resolved_at END,
		  review_resolved_reason = CASE WHEN $2 <> 'NEEDS_REVIEW' AND processing_status = 'NEEDS_REVIEW' THEN review_reason
		                                ELSE review_resolved_reason END
		WHERE id = $1`, d.id, status, reason, raw, now, gross, eligible)
	return err
}
