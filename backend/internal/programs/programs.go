package programs

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

// Program: baris loyalty_programs. Kolom keputusan bisnis boleh kosong selama DRAFT (SK-3, PP-11).
type Program struct {
	ID                 int64
	PublicID           uuid.UUID
	Code               string
	Name               string
	Status             string
	EffectiveFrom      time.Time
	EffectiveTo        *time.Time
	ActivationBasis    *string
	RedemptionHoldDays int
	ClaimWindowDays    *int
	ValueSource        *string
	ExpiryPolicy       *string
	ExpiryMonths       *int
	CreatedAt          time.Time
	ActivatedBy        *int64
}

const programCols = `p.id, p.public_id, p.code, p.name, p.status, p.effective_from, p.effective_to, p.activation_basis,
	p.redemption_hold_days, p.claim_window_days, p.value_source, p.expiry_policy, p.expiry_months, p.created_at,
	p.activated_by_approval_id`

func scanProgram(row pgx.Row) (*Program, error) {
	p := &Program{}
	err := row.Scan(&p.ID, &p.PublicID, &p.Code, &p.Name, &p.Status, &p.EffectiveFrom, &p.EffectiveTo, &p.ActivationBasis,
		&p.RedemptionHoldDays, &p.ClaimWindowDays, &p.ValueSource, &p.ExpiryPolicy, &p.ExpiryMonths, &p.CreatedAt, &p.ActivatedBy)
	return p, err
}

func programBy(ctx context.Context, q db.Q, cond string, args ...any) (*Program, error) {
	p, err := scanProgram(q.QueryRow(ctx, `SELECT `+programCols+` FROM loyalty_programs p WHERE `+cond, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, httpx.ErrNotFound()
	}
	return p, err
}

func (s *Service) programParam(ctx context.Context, q db.Q, r *http.Request, lock bool) (*Program, error) {
	pub, err := uuid.Parse(chi.URLParam(r, "program_id"))
	if err != nil {
		return nil, httpx.ErrNotFound()
	}
	cond := `p.public_id = $1`
	if lock {
		cond += ` FOR UPDATE`
	}
	return programBy(ctx, q, cond, pub)
}

// lockedFields: PP-8. Mesin membaca kolom ini setiap evaluasi, jadi tidak bisa diubah setelah program berlaku.
var lockedFields = []string{"code", "effective_from", "activation_basis", "redemption_hold_days", "claim_window_days",
	"value_source"}

// editableActive: kolom yang boleh diajukan saat program berlaku (PP-9).
var editableActive = map[string]bool{"name": true, "effective_to": true, "expiry_policy": true, "expiry_months": true}

type lockedField struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

type step struct {
	Code     string `json:"code"`
	Done     bool   `json:"done"`
	Blocking bool   `json:"blocking"`
	Detail   any    `json:"detail,omitempty"`
}

type readiness struct {
	Ready bool   `json:"ready"`
	Steps []step `json:"steps"`
}

type programSummary struct {
	ID            uuid.UUID `json:"id"`
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	Status        string    `json:"status"`
	EffectiveFrom Date      `json:"effective_from"`
	EffectiveTo   *Date     `json:"effective_to"`
}

type programView struct {
	programSummary
	ActivationBasis    *string         `json:"activation_basis"`
	RedemptionHoldDays int             `json:"redemption_hold_days"`
	ClaimWindowDays    *int            `json:"claim_window_days"`
	ValueSource        *string         `json:"value_source"`
	ExpiryPolicy       *string         `json:"expiry_policy"`
	ExpiryMonths       *int            `json:"expiry_months"`
	CreatedAt          time.Time       `json:"created_at"`
	ActivatedAt        *time.Time      `json:"activated_at"`
	ActivatedBy        *admin.AdminRef `json:"activated_by"`
	LockedFields       []lockedField   `json:"locked_fields"`
	Readiness          *readiness      `json:"readiness"`
	PendingChange      any             `json:"pending_change"`
	PendingRuleChange  any             `json:"pending_rule_change"`
	Settings           map[string]any  `json:"settings"`
}

func summary(p *Program) programSummary {
	return programSummary{ID: p.PublicID, Code: p.Code, Name: p.Name, Status: p.Status, EffectiveFrom: Date{p.EffectiveFrom},
		EffectiveTo: dptr(p.EffectiveTo)}
}

func (s *Service) handleListPrograms(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.pool.Query(r.Context(), `SELECT `+programCols+` FROM loyalty_programs p
		ORDER BY CASE p.status WHEN 'ACTIVE' THEN 0 WHEN 'DRAFT' THEN 1 ELSE 2 END, p.effective_from DESC, p.id DESC`)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (*Program, error) { return scanProgram(r) })
	if err != nil {
		return err
	}
	out := make([]programSummary, 0, len(list))
	for _, p := range list {
		out = append(out, summary(p))
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// settingKeys: nilai Konfigurasi sistem yang ditampilkan di A-21 (diubah di A-32).
var settingKeys = []string{"points.adjustment_approval_threshold_points", "redemption.high_value_threshold_points",
	"points.expiry_reminder_days"}

func (s *Service) view(ctx context.Context, q db.Q, pr *admin.Principal, p *Program) (*programView, error) {
	v := &programView{programSummary: summary(p), ActivationBasis: p.ActivationBasis, RedemptionHoldDays: p.RedemptionHoldDays,
		ClaimWindowDays: p.ClaimWindowDays, ValueSource: p.ValueSource, ExpiryPolicy: p.ExpiryPolicy,
		ExpiryMonths: p.ExpiryMonths, CreatedAt: p.CreatedAt, LockedFields: []lockedField{}, Settings: map[string]any{}}
	if p.ActivatedBy != nil {
		var at *time.Time
		var ref admin.AdminRef
		err := q.QueryRow(ctx, `SELECT a.decided_at, u.public_id, u.name FROM approval_requests a
			JOIN admin_users u ON u.id = a.checker_admin_id WHERE a.id = $1`, *p.ActivatedBy).Scan(&at, &ref.ID, &ref.Name)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		if err == nil {
			v.ActivatedAt, v.ActivatedBy = at, &ref
		}
	}
	if p.Status != "DRAFT" {
		for _, f := range lockedFields {
			v.LockedFields = append(v.LockedFields, lockedField{Field: f, Reason: "LOCKED_AFTER_ACTIVE"})
		}
	} else {
		rd, err := s.readiness(ctx, q, p)
		if err != nil {
			return nil, err
		}
		v.Readiness = rd
	}
	var err error
	if v.PendingChange, err = s.adm.PendingApproval(ctx, q, pr, "PROGRAM_CHANGE", entityProgram, p.ID); err != nil {
		return nil, err
	}
	if v.PendingRuleChange, err = s.adm.PendingApproval(ctx, q, pr, "POINT_RULE_CHANGE", entityProgram, p.ID); err != nil {
		return nil, err
	}
	rows, err := q.Query(ctx, `SELECT key, value FROM system_settings WHERE key = ANY($1)`, settingKeys)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for _, k := range settingKeys {
		v.Settings[k] = nil
	}
	for rows.Next() {
		var k string
		var raw json.RawMessage
		if err := rows.Scan(&k, &raw); err != nil {
			return nil, err
		}
		v.Settings[k] = raw
	}
	return v, rows.Err()
}

// readiness: langkah sebelum program draf bisa diajukan berlaku (A-21.3).
func (s *Service) readiness(ctx context.Context, q db.Q, p *Program) (*readiness, error) {
	missing := []string{}
	if p.ActivationBasis == nil {
		missing = append(missing, "activation_basis")
	}
	if p.ValueSource == nil {
		missing = append(missing, "value_source")
	}
	if p.ClaimWindowDays == nil {
		missing = append(missing, "claim_window_days")
	}
	if p.ExpiryPolicy == nil {
		missing = append(missing, "expiry_policy")
	}
	var hasRule bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM point_rule_versions WHERE program_id = $1
		AND membership_category IS NULL)`, p.ID).Scan(&hasRule); err != nil {
		return nil, err
	}
	var dbs int
	if err := q.QueryRow(ctx, `SELECT count(DISTINCT accurate_database_id) FROM eligible_products WHERE program_id = $1`,
		p.ID).Scan(&dbs); err != nil {
		return nil, err
	}
	rd := &readiness{Steps: []step{
		{Code: "SETTINGS", Done: len(missing) == 0, Blocking: true, Detail: map[string]any{"missing": missing}},
		{Code: "RULE_VERSION", Done: hasRule, Blocking: true},
		{Code: "ELIGIBLE_PRODUCTS", Done: dbs > 0, Blocking: false, Detail: map[string]any{"databases": dbs}},
	}}
	rd.Ready = true
	for _, st := range rd.Steps {
		if st.Blocking && !st.Done {
			rd.Ready = false
		}
	}
	return rd, nil
}

func (s *Service) handleGetProgram(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := s.programParam(ctx, s.pool, r, false)
	if err != nil {
		return err
	}
	v, err := s.view(ctx, s.pool, admin.PrincipalFrom(ctx), p)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, v, nil)
	return nil
}

// ---- input ----

var codeRe = regexp.MustCompile(`^[A-Z0-9_]{2,40}$`)

// programInput: kolom yang bisa diisi. Kunci yang tidak dikirim tidak diubah (PATCH); null = kosongkan (draf).
type programInput map[string]json.RawMessage

func (in programInput) has(k string) bool { _, ok := in[k]; return ok }

func (in programInput) str(k string, f httpx.Fields) (*string, bool) {
	raw, ok := in[k]
	if !ok {
		return nil, false
	}
	if string(raw) == "null" {
		return nil, true
	}
	var v string
	if err := json.Unmarshal(raw, &v); err != nil {
		f.Add(k, "INVALID")
		return nil, true
	}
	return &v, true
}

func (in programInput) num(k string, f httpx.Fields) (*int, bool) {
	raw, ok := in[k]
	if !ok {
		return nil, false
	}
	if string(raw) == "null" {
		return nil, true
	}
	var v int
	if err := json.Unmarshal(raw, &v); err != nil {
		f.Add(k, "INVALID")
		return nil, true
	}
	return &v, true
}

// apply menerapkan input ke salinan program lalu memvalidasi hasilnya.
func (s *Service) apply(p Program, in programInput, f httpx.Fields) Program {
	if v, ok := in.str("code", f); ok {
		if v == nil || !codeRe.MatchString(strings.TrimSpace(*v)) {
			f.Add("code", "INVALID")
		} else {
			p.Code = strings.TrimSpace(*v)
		}
	}
	if v, ok := in.str("name", f); ok {
		if v == nil {
			f.Add("name", "REQUIRED")
		} else if n := utf8.RuneCountInString(strings.TrimSpace(*v)); n < 3 || n > 100 {
			f.Add("name", "INVALID_LENGTH")
		} else {
			p.Name = strings.TrimSpace(*v)
		}
	}
	if v, ok := in.str("effective_from", f); ok {
		if v == nil {
			f.Add("effective_from", "REQUIRED")
		} else if t := parseDate("effective_from", *v, f); t != nil {
			p.EffectiveFrom = *t
		}
	}
	if v, ok := in.str("effective_to", f); ok {
		p.EffectiveTo = nil
		if v != nil {
			p.EffectiveTo = parseDate("effective_to", *v, f)
		}
	}
	if v, ok := in.str("activation_basis", f); ok {
		if v != nil && *v != "INVOICE_ISSUED" && *v != "INVOICE_PAID" && *v != "MANUAL" {
			f.Add("activation_basis", "INVALID")
		}
		p.ActivationBasis = v
	}
	if v, ok := in.num("redemption_hold_days", f); ok {
		if v == nil || *v < 0 || *v > 365 {
			f.Add("redemption_hold_days", "INVALID")
		} else {
			p.RedemptionHoldDays = *v
		}
	}
	if v, ok := in.num("claim_window_days", f); ok {
		if v != nil && (*v < 0 || *v > 3650) {
			f.Add("claim_window_days", "INVALID")
		}
		p.ClaimWindowDays = v
	}
	if v, ok := in.str("value_source", f); ok {
		switch {
		case v == nil, *v == "SALES_INVOICE": // V-1: nilai dari baris faktur (dokumen 48 §6)
		case *v == "DELIVERY_ORDER":
			f.Add("value_source", "NOT_SUPPORTED") // DO tidak disinkron lagi sejak V-1
		default:
			f.Add("value_source", "INVALID")
		}
		p.ValueSource = v
	}
	if v, ok := in.str("expiry_policy", f); ok {
		if v != nil && *v != "NONE" && *v != "MONTHS_FROM_ACTIVATION" {
			f.Add("expiry_policy", "INVALID")
		}
		p.ExpiryPolicy = v
	}
	if v, ok := in.num("expiry_months", f); ok {
		p.ExpiryMonths = v
	}
	if p.ExpiryPolicy != nil && *p.ExpiryPolicy == "NONE" {
		p.ExpiryMonths = nil
	}
	if p.ExpiryPolicy != nil && *p.ExpiryPolicy == "MONTHS_FROM_ACTIVATION" &&
		(p.ExpiryMonths == nil || *p.ExpiryMonths < 1 || *p.ExpiryMonths > 120) {
		f.Add("expiry_months", "INVALID")
	}
	if p.EffectiveTo != nil && p.EffectiveTo.Before(p.EffectiveFrom) {
		f.Add("effective_to", "BEFORE_START")
	}
	for k := range in {
		switch k {
		case "code", "name", "effective_from", "effective_to", "activation_basis", "redemption_hold_days",
			"claim_window_days", "value_source", "expiry_policy", "expiry_months", "reason":
		default:
			f.Add(k, "UNKNOWN_FIELD")
		}
	}
	return p
}

// draftLocked: draf yang sedang diajukan berlaku tidak boleh diubah, agar yang disetujui checker sama dengan yang
// ia periksa (dokumen 32 I3b2-11). Dipakai untuk kolom program dan versi pertama aturan.
func draftLocked(ctx context.Context, q db.Q, programID int64) error {
	var pending bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM approval_requests WHERE status = 'PENDING'
		AND action_type = 'PROGRAM_CHANGE' AND entity_type = $1 AND entity_id = $2)`, entityProgram, programID).Scan(&pending); err != nil {
		return err
	}
	if pending {
		return httpx.E(409, "STATE_CONFLICT", "draf sedang diajukan berlaku").With("reason", "ACTIVATION_PENDING")
	}
	return nil
}

func decodeInput(r *http.Request) (programInput, error) {
	in := programInput{}
	if err := httpx.Decode(r, &in); err != nil {
		return nil, err
	}
	return in, nil
}

func (s *Service) handleCreateProgram(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	pr := admin.PrincipalFrom(ctx)
	in, err := decodeInput(r)
	if err != nil {
		return err
	}
	f := httpx.Fields{}
	for _, k := range []string{"code", "name", "effective_from"} {
		if !in.has(k) {
			f.Add(k, "REQUIRED")
		}
	}
	if in.has("reason") {
		f.Add("reason", "UNKNOWN_FIELD")
	}
	p := s.apply(Program{Status: "DRAFT"}, in, f)
	if err := f.Err(); err != nil {
		return err
	}
	var out *programView
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var drafts int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM loyalty_programs WHERE status = 'DRAFT'`).Scan(&drafts); err != nil {
			return err
		}
		if drafts > 0 {
			return httpx.E(409, "DRAFT_EXISTS", "masih ada program draf; selesaikan dulu")
		}
		pub := uuid.Must(uuid.NewV7())
		sp, err := tx.Begin(ctx)
		if err != nil {
			return err
		}
		_, err = sp.Exec(ctx, `INSERT INTO loyalty_programs (public_id, code, name, status, effective_from, effective_to,
			  activation_basis, redemption_hold_days, claim_window_days, value_source, expiry_policy, expiry_months,
			  created_by_admin_id)
			VALUES ($1, $2, $3, 'DRAFT', $4, $5, $6, $7, $8, $9, $10, $11, $12)`, pub, p.Code, p.Name, p.EffectiveFrom,
			p.EffectiveTo, p.ActivationBasis, p.RedemptionHoldDays, p.ClaimWindowDays, p.ValueSource, p.ExpiryPolicy,
			p.ExpiryMonths, pr.AdminID)
		if err != nil {
			_ = sp.Rollback(ctx)
			if db.IsUniqueViolation(err, "loyalty_programs_code_key") {
				return httpx.Fields{"code": "TAKEN"}.Err()
			}
			return err
		}
		if err := sp.Commit(ctx); err != nil {
			return err
		}
		np, err := programBy(ctx, tx, `p.public_id = $1`, pub)
		if err != nil {
			return err
		}
		if err := audit(ctx, tx, pr.AdminID, "program.create", entityProgram, pub.String(), nil, nil, snapshot(np)); err != nil {
			return err
		}
		out, err = s.view(ctx, tx, pr, np)
		return err
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 201, out, nil)
	return nil
}

func snapshot(p *Program) map[string]any {
	return map[string]any{"code": p.Code, "name": p.Name, "status": p.Status, "effective_from": Date{p.EffectiveFrom},
		"effective_to": dptr(p.EffectiveTo), "activation_basis": p.ActivationBasis,
		"redemption_hold_days": p.RedemptionHoldDays, "claim_window_days": p.ClaimWindowDays,
		"value_source": p.ValueSource, "expiry_policy": p.ExpiryPolicy, "expiry_months": p.ExpiryMonths}
}

// programChangePayload: PROGRAM_CHANGE (PP-9). Activate = program draf diberlakukan.
type programChangePayload struct {
	ProgramID string         `json:"program_id"`
	Activate  bool           `json:"activate,omitempty"`
	Changes   map[string]any `json:"changes,omitempty"`
	Reason    string         `json:"reason"`
}

func (s *Service) handlePatchProgram(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	pr := admin.PrincipalFrom(ctx)
	in, err := decodeInput(r)
	if err != nil {
		return err
	}
	var key string
	var status int
	var out any
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		p, err := s.programParam(ctx, tx, r, true)
		if err != nil {
			return err
		}
		f := httpx.Fields{}
		switch p.Status {
		case "ENDED":
			return httpx.E(409, "PROGRAM_ENDED", "program sudah berakhir")
		case "DRAFT":
			if err := draftLocked(ctx, tx, p.ID); err != nil {
				return err
			}
			if in.has("reason") {
				f.Add("reason", "UNKNOWN_FIELD")
			}
			np := s.apply(*p, in, f)
			if err := f.Err(); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE loyalty_programs SET code = $2, name = $3, effective_from = $4, effective_to = $5,
				  activation_basis = $6, redemption_hold_days = $7, claim_window_days = $8, value_source = $9,
				  expiry_policy = $10, expiry_months = $11 WHERE id = $1`, p.ID, np.Code, np.Name, np.EffectiveFrom,
				np.EffectiveTo, np.ActivationBasis, np.RedemptionHoldDays, np.ClaimWindowDays, np.ValueSource,
				np.ExpiryPolicy, np.ExpiryMonths); err != nil {
				if db.IsUniqueViolation(err, "loyalty_programs_code_key") {
					return httpx.Fields{"code": "TAKEN"}.Err()
				}
				return err
			}
			// Versi pertama aturan selalu mulai tanggal mulai program (A-19.4).
			if !np.EffectiveFrom.Equal(p.EffectiveFrom) {
				if _, err := tx.Exec(ctx, `UPDATE point_rule_versions SET effective_from = $2 WHERE program_id = $1
					AND version_no = 1`, p.ID, np.EffectiveFrom); err != nil {
					return err
				}
			}
			if err := audit(ctx, tx, pr.AdminID, "program.update", entityProgram, p.PublicID.String(), nil, snapshot(p),
				snapshot(&np)); err != nil {
				return err
			}
			fresh, err := programBy(ctx, tx, `p.id = $1`, p.ID)
			if err != nil {
				return err
			}
			status = 200
			out, err = s.view(ctx, tx, pr, fresh)
			return err
		}
		// ACTIVE: PP-9, lewat maker-checker. Kolom terkunci → FIELD_LOCKED (PP-8).
		locked := httpx.Fields{}
		for k := range in {
			if k != "reason" && !editableActive[k] {
				locked.Add(k, "LOCKED")
			}
		}
		if len(locked) > 0 {
			e := httpx.E(422, "FIELD_LOCKED", "kolom terkunci sejak program berlaku")
			return e.With("fields", map[string]string(locked))
		}
		if key, err = requireIdem(r); err != nil {
			return err
		}
		reasonRaw, _ := in.str("reason", f)
		reason, code := textCode(reasonRaw)
		if code != "" {
			f.Add("reason", code)
		}
		np := s.apply(*p, in, f)
		changes := map[string]any{}
		if in.has("name") && np.Name != p.Name {
			changes["name"] = np.Name
		}
		if in.has("effective_to") && !sameDate(np.EffectiveTo, p.EffectiveTo) {
			if np.EffectiveTo != nil && np.EffectiveTo.Before(s.tomorrow()) {
				f.Add("effective_to", "MIN_TOMORROW")
			}
			changes["effective_to"] = dptr(np.EffectiveTo)
		}
		if (in.has("expiry_policy") || in.has("expiry_months")) &&
			(!sameStr(np.ExpiryPolicy, p.ExpiryPolicy) || !sameInt(np.ExpiryMonths, p.ExpiryMonths)) {
			changes["expiry_policy"], changes["expiry_months"] = np.ExpiryPolicy, np.ExpiryMonths
		}
		if np.ExpiryPolicy == nil {
			f.Add("expiry_policy", "REQUIRED")
		}
		if err := f.Err(); err != nil {
			return err
		}
		if len(changes) == 0 {
			return httpx.E(422, "NO_CHANGES", "tidak ada perubahan")
		}
		status = 202
		row, _, err := s.adm.CreateApproval(ctx, tx, pr, admin.ApprovalInput{ActionType: "PROGRAM_CHANGE",
			Payload: programChangePayload{ProgramID: p.PublicID.String(), Changes: changes, Reason: reason},
			Summary: "Ubah pengaturan program " + p.Name, EntityType: entityProgram, EntityID: &p.ID,
			MakerNote: &reason, IdempotencyKey: key})
		if err != nil {
			return err
		}
		out, err = s.adm.ApprovalView(ctx, tx, pr, row)
		return err
	})
	if err != nil {
		return err
	}
	httpx.Data(w, status, out, nil)
	return nil
}

func sameDate(a, b *time.Time) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && a.Equal(*b))
}
func sameStr(a, b *string) bool { return (a == nil && b == nil) || (a != nil && b != nil && *a == *b) }
func sameInt(a, b *int) bool    { return (a == nil && b == nil) || (a != nil && b != nil && *a == *b) }

func (s *Service) handleActivateProgram(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	key, err := requireIdem(r)
	if err != nil {
		return err
	}
	var body struct {
		Reason *string `json:"reason"`
	}
	if err := httpx.Decode(r, &body); err != nil {
		return err
	}
	reason, code := textCode(body.Reason)
	if code != "" {
		return httpx.Fields{"reason": code}.Err()
	}
	return db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		p, err := s.programParam(ctx, tx, r, true)
		if err != nil {
			return err
		}
		if p.Status != "DRAFT" {
			return httpx.E(409, "STATE_CONFLICT", "program bukan draf").With("status", p.Status)
		}
		if err := s.checkActivatable(ctx, tx, p); err != nil {
			return err
		}
		return s.submit(w, r, tx, admin.ApprovalInput{ActionType: "PROGRAM_CHANGE",
			Payload: programChangePayload{ProgramID: p.PublicID.String(), Activate: true, Reason: reason},
			Summary: "Berlakukan program " + p.Name, EntityType: entityProgram, EntityID: &p.ID, MakerNote: &reason,
			IdempotencyKey: key})
	})
}

// checkActivatable: kesiapan (PROGRAM_NOT_READY) dan tidak tumpang tindih dengan program berlaku lain
// (dua program pada tanggal DO yang sama membuat DO masuk Perlu ditinjau, MULTIPLE_PROGRAMS).
func (s *Service) checkActivatable(ctx context.Context, q db.Q, p *Program) error {
	rd, err := s.readiness(ctx, q, p)
	if err != nil {
		return err
	}
	if !rd.Ready {
		return httpx.E(422, "PROGRAM_NOT_READY", "program belum siap diberlakukan").With("steps", rd.Steps)
	}
	var other *string
	err = q.QueryRow(ctx, `SELECT code FROM loyalty_programs WHERE id <> $1 AND status IN ('ACTIVE', 'ENDED')
		AND daterange(effective_from, effective_to, '[]') && daterange($2::date, $3::date, '[]') LIMIT 1`,
		p.ID, p.EffectiveFrom, p.EffectiveTo).Scan(&other)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if other != nil {
		return httpx.E(409, "PROGRAM_OVERLAP", "periode program bertumpang tindih dengan program lain").With("program", *other)
	}
	return nil
}

// ---- executor PROGRAM_CHANGE ----

type programExecutor struct{ s *Service }

func (e programExecutor) load(ctx context.Context, q db.Q, req *admin.ApprovalRow, lock bool) (*Program, *programChangePayload, error) {
	var pl programChangePayload
	if err := decodePayload(req, &pl); err != nil {
		return nil, nil, err
	}
	if req.EntityID == nil {
		return nil, nil, errors.New("PROGRAM_CHANGE tanpa entity_id")
	}
	cond := `p.id = $1`
	if lock {
		cond += ` FOR UPDATE`
	}
	p, err := programBy(ctx, q, cond, *req.EntityID)
	return p, &pl, err
}

func (e programExecutor) Execute(ctx context.Context, tx pgx.Tx, req *admin.ApprovalRow) error {
	s := e.s
	p, pl, err := e.load(ctx, tx, req, true)
	if err != nil {
		return err
	}
	if pl.Activate {
		if p.Status != "DRAFT" {
			return httpx.E(409, "STATE_CONFLICT", "program bukan draf").With("status", p.Status)
		}
		if err := s.checkActivatable(ctx, tx, p); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE loyalty_programs SET status = 'ACTIVE', activated_by_approval_id = $2 WHERE id = $1`,
			p.ID, req.ID); err != nil {
			return err
		}
		// DO di database yang poinnya sudah berjalan dan bertanggal dalam periode program dihitung ulang
		// (sebelumnya tanpa program, V4 NO_PROGRAM).
		if err := s.requeueFrom(ctx, tx, nil, p.EffectiveFrom, p.EffectiveTo); err != nil {
			return err
		}
		return audit(ctx, tx, req.MakerID, "program.activate", entityProgram, p.PublicID.String(), nil,
			map[string]any{"status": "DRAFT"}, map[string]any{"status": "ACTIVE", "approval_request_id": req.PublicID})
	}
	if p.Status != "ACTIVE" {
		return httpx.E(409, "STATE_CONFLICT", "program tidak berlaku").With("status", p.Status)
	}
	np := *p
	in := programInput{}
	for k, v := range pl.Changes {
		raw, err := json.Marshal(v)
		if err != nil {
			return err
		}
		in[k] = raw
	}
	f := httpx.Fields{}
	np = s.apply(np, in, f)
	if err := f.Err(); err != nil {
		return err
	}
	// PP-2: tanggal berakhir yang sudah lewat tidak boleh diberlakukan surut.
	if in.has("effective_to") && np.EffectiveTo != nil && np.EffectiveTo.Before(s.today()) {
		return httpx.E(422, "RULE_DATE_PASSED", "tanggal berakhir sudah lewat")
	}
	if np.EffectiveTo != nil {
		if err := s.checkNoLaterVersions(ctx, tx, p.ID, *np.EffectiveTo); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE loyalty_programs SET name = $2, effective_to = $3, expiry_policy = $4,
		expiry_months = $5 WHERE id = $1`, p.ID, np.Name, np.EffectiveTo, np.ExpiryPolicy, np.ExpiryMonths); err != nil {
		return err
	}
	return audit(ctx, tx, req.MakerID, "program.update", entityProgram, p.PublicID.String(), nil, snapshot(p), snapshot(&np))
}

// checkNoLaterVersions: program tidak boleh berakhir sebelum versi aturan yang sudah dijadwalkan.
func (s *Service) checkNoLaterVersions(ctx context.Context, q db.Q, programID int64, to time.Time) error {
	var later bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM point_rule_versions WHERE program_id = $1 AND effective_from > $2)`,
		programID, to).Scan(&later); err != nil {
		return err
	}
	if later {
		return httpx.E(422, "RULE_AFTER_END", "ada versi aturan yang mulai setelah tanggal berakhir")
	}
	return nil
}

func (e programExecutor) Diff(ctx context.Context, q db.Q, req *admin.ApprovalRow) ([]admin.DiffItem, error) {
	p, pl, err := e.load(ctx, q, req, false)
	if err != nil {
		return nil, err
	}
	if pl.Activate {
		return []admin.DiffItem{{Field: "status", Before: p.Status, After: "ACTIVE"},
			{Field: "effective_from", Before: nil, After: Date{p.EffectiveFrom}},
			{Field: "effective_to", Before: nil, After: dptr(p.EffectiveTo)},
			{Field: "activation_basis", Before: nil, After: p.ActivationBasis},
			{Field: "redemption_hold_days", Before: nil, After: p.RedemptionHoldDays},
			{Field: "claim_window_days", Before: nil, After: p.ClaimWindowDays},
			{Field: "value_source", Before: nil, After: p.ValueSource},
			{Field: "expiry_policy", Before: nil, After: p.ExpiryPolicy},
			{Field: "expiry_months", Before: nil, After: p.ExpiryMonths}}, nil
	}
	cur := snapshot(p)
	out := []admin.DiffItem{}
	for _, k := range []string{"name", "effective_to", "expiry_policy", "expiry_months"} {
		if v, ok := pl.Changes[k]; ok {
			out = append(out, admin.DiffItem{Field: k, Before: cur[k], After: v})
		}
	}
	return out, nil
}

// DueProgramChange: tanggal yang membuat pengajuan PROGRAM_CHANGE lewat (I3b-5); nil bila tidak berbatas.
func dueProgramChange(payload []byte) *time.Time {
	var pl programChangePayload
	if json.Unmarshal(payload, &pl) != nil || pl.Activate {
		return nil
	}
	v, ok := pl.Changes["effective_to"].(string)
	if !ok {
		return nil
	}
	t, err := time.Parse(time.DateOnly, v)
	if err != nil {
		return nil
	}
	return &t
}
