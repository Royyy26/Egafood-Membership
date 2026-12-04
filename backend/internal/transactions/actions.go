package transactions

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/points"
)

// conflict: 409 STATE_CONFLICT dengan alasan di details.reason. Kode error baru hanya untuk kasus yang disebut di
// rancangan (DO_NOT_IN_REVIEW dokumen 27, INSUFFICIENT_BALANCE dokumen 29); sisanya memakai katalog dokumen 19 §4.
func conflict(reason, msg string) error { return httpx.ErrConflict(msg).With("reason", reason) }

func audit(ctx context.Context, q db.Q, action, entityType, entityID string, dbID int64, before, after any) error {
	p := admin.PrincipalFrom(ctx)
	return admin.Audit(ctx, q, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID, Action: action,
		EntityType: entityType, EntityID: entityID, DBID: &dbID, Before: before, After: after})
}

// ---- simulasi (A-04.3, RD-6) ----

type simulationView struct {
	Outcome      string       `json:"outcome"`
	State        string       `json:"state"`
	TargetPoints int64        `json:"target_points"`
	EnginePosted int64        `json:"engine_posted_points"`
	DeltaPoints  int64        `json:"delta_points"`
	Bucket       *string      `json:"bucket"`
	Calculation  *calculation `json:"calculation"`
	Checks       []checkView  `json:"checks"`
	Issues       []issueView  `json:"issues"`
}

func simView(sim *points.Simulation, lines []lineView, inclusive *bool) simulationView {
	v := simulationView{Outcome: sim.Outcome, State: sim.State, TargetPoints: sim.Target, EnginePosted: sim.Posted.Effective(),
		DeltaPoints: sim.Delta, Bucket: nilIfEmpty(sim.Bucket), Checks: []checkView{}}
	if ev := sim.Eval; ev != nil {
		for _, c := range ev.Checks {
			v.Checks = append(v.Checks, checkView{ID: c.ID, Code: c.Code, Passed: c.OK, Detail: c.Detail})
		}
		v.Calculation = calcOf(ev, lines, inclusive)
	}
	v.Issues = issueViews(sim.Eval)
	return v
}

func (s *Service) handleSimulate(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	ref, err := s.doParam(ctx, s.pool, r, false)
	if err != nil {
		return err
	}
	if ref.Processing == "IGNORED" {
		return conflict("DO_IGNORED", "Faktur diabaikan dan tidak dihitung")
	}
	sim, err := s.pts.Simulate(ctx, ref.ID)
	if err != nil {
		return err
	}
	lines, err := s.lines(ctx, s.pool, ref.ID)
	if err != nil {
		return err
	}
	var inclusive *bool
	if err := s.pool.QueryRow(ctx, `SELECT inclusive_tax FROM delivery_orders WHERE id = $1`, ref.ID).Scan(&inclusive); err != nil {
		return err
	}
	v := simView(sim, lines, inclusive)
	if err := audit(ctx, s.pool, "delivery_order.simulate", entityDO, ref.PublicID.String(), ref.DBID, nil,
		map[string]any{"outcome": v.Outcome, "target_points": v.TargetPoints, "engine_posted_points": v.EnginePosted,
			"delta_points": v.DeltaPoints}); err != nil {
		return err
	}
	httpx.Data(w, 200, v, nil)
	return nil
}

// ---- proses ulang dan sinkron ulang ----

func (s *Service) handleReprocess(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	return db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		ref, err := s.doParam(ctx, tx, r, true)
		if err != nil {
			return err
		}
		if ref.Processing == "IGNORED" {
			return conflict("DO_IGNORED", "Faktur diabaikan; kembalikan dulu")
		}
		var status string
		if err := tx.QueryRow(ctx, `SELECT point_processing_status FROM accurate_databases WHERE id = $1`, ref.DBID).
			Scan(&status); err != nil {
			return err
		}
		if status != "RUNNING" {
			return conflict("POINTS_PAUSED", "pemrosesan poin database ini dijeda")
		}
		if err := s.pts.Enqueue(ctx, tx, "ADMIN", ref.ID); err != nil {
			return err
		}
		if err := audit(ctx, tx, "delivery_order.reprocess", entityDO, ref.PublicID.String(), ref.DBID, nil, nil); err != nil {
			return err
		}
		httpx.Data(w, 202, map[string]any{"queued": true}, nil)
		return nil
	})
}

func (s *Service) handleSync(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	return db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		ref, err := s.doParam(ctx, tx, r, false)
		if err != nil {
			return err
		}
		blocked, err := s.sync.DOSyncBlocked(ctx, tx, ref.DBID)
		if err != nil {
			return err
		}
		switch blocked {
		case "":
		case "ACCURATE_DISCONNECTED":
			return httpx.E(409, blocked, "akun Accurate tidak terhubung") // RDB-3
		default:
			return conflict(blocked, "sinkron ulang faktur tidak bisa dijalankan sekarang")
		}
		queued, err := s.sync.QueueDOSync(ctx, tx, ref.ID, p.AdminID)
		if err != nil {
			return err
		}
		if queued {
			if err := audit(ctx, tx, "delivery_order.sync", entityDO, ref.PublicID.String(), ref.DBID, nil, nil); err != nil {
				return err
			}
		}
		// already_queued: job yang sama masih antre; tidak dibuat dua kali.
		httpx.Data(w, 202, map[string]any{"queued": true, "already_queued": !queued}, nil)
		return nil
	})
}

// ---- adjustment terikat DO (A-04.4; RD-2, RD-3, RD-4, I3-7) ----

type adjustPayload struct {
	DeliveryOrderID string `json:"delivery_order_id"`
	MembershipID    string `json:"membership_id"`
	Points          int64  `json:"points"`
	Bucket          string `json:"bucket"`
	ReasonCode      string `json:"reason_code"`
	Note            string `json:"note,omitempty"`
}

// maxAdjust: batas teknis agar angka tidak meluap; bukan aturan bisnis (ambang approval OBD-23 tidak dipakai, RD-2).
const maxAdjust = 1_000_000_000_000

func (s *Service) handleAdjust(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	key, err := requireIdem(r)
	if err != nil {
		return err
	}
	var body struct {
		Points     *int64  `json:"points"`
		Bucket     *string `json:"bucket"`
		ReasonCode *string `json:"reason_code"`
		Note       *string `json:"note"`
	}
	if err := httpx.Decode(r, &body); err != nil {
		return err
	}
	f := httpx.Fields{}
	switch {
	case body.Points == nil:
		f.Add("points", "REQUIRED")
	case *body.Points == 0 || *body.Points > maxAdjust || *body.Points < -maxAdjust:
		f.Add("points", "OUT_OF_RANGE")
	}
	if body.Bucket == nil {
		f.Add("bucket", "REQUIRED")
	} else if *body.Bucket != "PENDING" && *body.Bucket != "AVAILABLE" {
		f.Add("bucket", "INVALID")
	}
	if body.ReasonCode == nil || strings.TrimSpace(*body.ReasonCode) == "" {
		f.Add("reason_code", "REQUIRED")
	}
	note := ""
	if body.Note != nil {
		note = strings.TrimSpace(*body.Note)
		if utf8.RuneCountInString(note) > reasonMax {
			f.Add("note", "TOO_LONG")
		}
	}
	if err := f.Err(); err != nil {
		return err
	}
	return db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		ref, err := s.doParam(ctx, tx, r, true)
		if err != nil {
			return err
		}
		var requiresNote bool
		err = tx.QueryRow(ctx, `SELECT requires_note FROM reason_codes WHERE context = 'MANUAL_ADJUSTMENT' AND code = $1
			AND active`, *body.ReasonCode).Scan(&requiresNote)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.Fields{"reason_code": "INVALID"}.Err()
		}
		if err != nil {
			return err
		}
		if requiresNote && utf8.RuneCountInString(note) < reasonMin {
			code := "REQUIRED"
			if note != "" {
				code = "TOO_SHORT"
			}
			return httpx.Fields{"note": code}.Err()
		}
		// Pengajuan yang masih menunggu ditangani CreateApproval: kunci sama → pengajuan yang sama (idempoten),
		// kunci lain → 409 APPROVAL_ALREADY_PENDING.
		blocked, bucket, err := s.adjustBlock(ctx, tx, ref, nil)
		if err != nil {
			return err
		}
		switch blocked {
		case "":
		case "DO_NEEDS_REVIEW":
			return httpx.E(409, blocked, "Faktur sedang ditinjau") // RD-4
		default:
			return conflict(blocked, "adjustment tidak bisa diajukan untuk faktur ini")
		}
		if *body.Bucket != bucket {
			return httpx.Fields{"bucket": "MISMATCH"}.Err()
		}
		posted, err := points.AccrualOf(ctx, tx, ref.ID)
		if err != nil {
			return err
		}
		bal, err := points.MemberBalance(ctx, tx, *posted.MembershipID)
		if err != nil {
			return err
		}
		if bal.Available+*body.Points < 0 {
			return insufficient(bal.Available)
		}
		var member string
		if err := tx.QueryRow(ctx, `SELECT public_id::text FROM memberships WHERE id = $1`, *posted.MembershipID).
			Scan(&member); err != nil {
			return err
		}
		pl := adjustPayload{DeliveryOrderID: ref.PublicID.String(), MembershipID: member, Points: *body.Points,
			Bucket: bucket, ReasonCode: *body.ReasonCode, Note: note}
		var makerNote *string
		if note != "" {
			makerNote = &note
		}
		return s.submit(w, r, tx, admin.ApprovalInput{ActionType: "DO_POINT_ADJUSTMENT", Payload: pl,
			Summary: fmt.Sprintf("Adjustment %+d poin untuk faktur %s", *body.Points, ref.Number), EntityType: entityDO,
			EntityID: &ref.ID, DBID: &ref.DBID, MakerNote: makerNote, IdempotencyKey: key})
	})
}

func insufficient(available int64) error {
	return httpx.E(422, "INSUFFICIENT_BALANCE", "saldo poin member tidak cukup").With("available_points", available)
}

// ---- abaikan dan kembalikan DO (RV-2) ----

type ignorePayload struct {
	DeliveryOrderID string `json:"delivery_order_id"`
	Reason          string `json:"reason"`
}

func (s *Service) handleIgnoreDO(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var body struct {
		Reason *string `json:"reason"`
	}
	if err := httpx.Decode(r, &body); err != nil {
		return err
	}
	reason, err := requiredText("reason", body.Reason)
	if err != nil {
		return err
	}
	p := admin.PrincipalFrom(ctx)
	var ref *doRef
	direct := false
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		ref, err = s.doParam(ctx, tx, r, true)
		if err != nil {
			return err
		}
		if ref.Processing != "NEEDS_REVIEW" {
			return httpx.E(409, "DO_NOT_IN_REVIEW", "Faktur tidak sedang ditinjau")
		}
		var hasLedger bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM point_ledger WHERE delivery_order_id = $1)`, ref.ID).
			Scan(&hasLedger); err != nil {
			return err
		}
		if hasLedger {
			// Poin yang sudah tercatat menjadi tetap: maker-checker (RV-2).
			key, err := requireIdem(r)
			if err != nil {
				return err
			}
			return s.submit(w, r, tx, admin.ApprovalInput{ActionType: "DO_REVIEW_IGNORE",
				Payload: ignorePayload{DeliveryOrderID: ref.PublicID.String(), Reason: reason},
				Summary: "Abaikan faktur " + ref.Number, EntityType: entityDO, EntityID: &ref.ID, DBID: &ref.DBID,
				MakerNote: &reason, IdempotencyKey: key})
		}
		direct = true
		return s.ignoreDO(ctx, tx, ref.ID, p.AdminID, reason, ref.PublicID.String(), ref.DBID, nil)
	})
	if err != nil || !direct {
		return err
	}
	v, err := s.detail(ctx, s.pool, ref)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, v, nil)
	return nil
}

// ignoreDO menandai DO IGNORED. Mesin tidak mengevaluasinya lagi sampai dikembalikan; poin yang sudah tercatat tetap.
func (s *Service) ignoreDO(ctx context.Context, tx pgx.Tx, doID, adminID int64, reason, pub string, dbID int64,
	approvalID *int64) error {
	var reviewReason *string
	err := tx.QueryRow(ctx, `UPDATE delivery_orders SET processing_status = 'IGNORED', ignored_at = $2,
		  ignored_by_admin_id = $3, ignore_reason = $4, review_resolved_at = $2, review_resolved_reason = review_reason,
		  review_since = NULL, updated_at = $2
		WHERE id = $1 AND processing_status = 'NEEDS_REVIEW' RETURNING review_reason`, doID, s.now(), adminID, reason).
		Scan(&reviewReason)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.E(409, "DO_NOT_IN_REVIEW", "Faktur tidak sedang ditinjau")
	}
	if err != nil {
		return err
	}
	after := map[string]any{"processing_status": "IGNORED", "reason": reason}
	if approvalID != nil {
		after["approval_request_id"] = *approvalID
	}
	return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &adminID, Action: "delivery_order.ignore",
		EntityType: entityDO, EntityID: pub, DBID: &dbID,
		Before: map[string]any{"processing_status": "NEEDS_REVIEW", "review_reason": reviewReason}, After: after})
}

func (s *Service) handleRestoreDO(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var ref *doRef
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		ref, err = s.doParam(ctx, tx, r, true)
		if err != nil {
			return err
		}
		var reason *string
		err = tx.QueryRow(ctx, `UPDATE delivery_orders SET processing_status = 'OK', ignored_at = NULL,
			  ignored_by_admin_id = NULL, ignore_reason = NULL, updated_at = $2
			FROM (SELECT ignore_reason AS old FROM delivery_orders WHERE id = $1) o
			WHERE id = $1 AND processing_status = 'IGNORED' RETURNING o.old`, ref.ID, s.now()).Scan(&reason)
		if errors.Is(err, pgx.ErrNoRows) {
			return conflict("DO_NOT_IGNORED", "Faktur tidak sedang diabaikan")
		}
		if err != nil {
			return err
		}
		if err := audit(ctx, tx, "delivery_order.restore", entityDO, ref.PublicID.String(), ref.DBID,
			map[string]any{"processing_status": "IGNORED", "reason": reason}, map[string]any{"processing_status": "OK"}); err != nil {
			return err
		}
		return s.requeue(ctx, tx, ref.DBID, "ADMIN", ref.ID)
	})
	if err != nil {
		return err
	}
	ref.Processing = "OK"
	v, err := s.detail(ctx, s.pool, ref)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, v, nil)
	return nil
}
