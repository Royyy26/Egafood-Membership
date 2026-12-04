package programs

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/membercat"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

// Kategori member yang boleh punya nilai Rupiah per poin sendiri dibaca dari member_categories (dokumen 51 KM-4).
// Kategori tanpa nilai sendiri memakai nilai umum.

var rupiahRe = regexp.MustCompile(`^[0-9]{1,16}(\.[0-9]{1,2})?$`)

// rupiah memvalidasi Rupiah per 1 poin: lebih dari 0, maksimal 2 angka di belakang koma (V1-5, dokumen 48 §6).
func rupiah(field string, v *string, required bool, f httpx.Fields) *string {
	if v == nil || *v == "" {
		if required {
			f.Add(field, "REQUIRED")
		}
		return nil
	}
	if !rupiahRe.MatchString(*v) {
		f.Add(field, "INVALID_FORMAT")
		return nil
	}
	n, err := strconv.ParseFloat(*v, 64)
	if err != nil || n <= 0 {
		f.Add(field, "OUT_OF_RANGE")
		return nil
	}
	return v
}

// rulePayload: POINT_RULE_CHANGE. Rupiah per poin dalam string desimal (sama dengan PointCalculation.rupiah_per_point).
type rulePayload struct {
	ProgramID     string             `json:"program_id"`
	VersionNo     int                `json:"version_no"`
	EffectiveFrom string             `json:"effective_from"`
	GeneralRupiah string             `json:"general_rupiah_per_point"`
	Categories    map[string]*string `json:"categories"`
	Reason        string             `json:"reason"`
}

type ruleInput struct {
	EffectiveFrom *string            `json:"effective_from"`
	GeneralRupiah *string            `json:"general_rupiah_per_point"`
	Categories    map[string]*string `json:"categories"`
	Reason        *string            `json:"reason"`
}

// ruleRow: satu baris point_rule_versions.
type ruleRow struct {
	ID          int64
	VersionNo   int
	Category    *string
	Rupiah      string // Rupiah per 1 poin
	From        time.Time
	To          *time.Time
	ApprovalID  *int64
	CreatedBy   int64
	Reason      *string
	CreatedAtTs time.Time
}

func loadRules(ctx context.Context, q db.Q, programID int64) ([]ruleRow, error) {
	rows, err := q.Query(ctx, `SELECT id, version_no, membership_category, trim_scale(rupiah_per_point)::text, effective_from,
		effective_to, approval_request_id, created_by_admin_id, change_reason, created_at
		FROM point_rule_versions WHERE program_id = $1 ORDER BY version_no, membership_category NULLS FIRST`, programID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (ruleRow, error) {
		var x ruleRow
		err := r.Scan(&x.ID, &x.VersionNo, &x.Category, &x.Rupiah, &x.From, &x.To, &x.ApprovalID, &x.CreatedBy,
			&x.Reason, &x.CreatedAtTs)
		return x, err
	})
}

type versionView struct {
	VersionNo     int                `json:"version_no"`
	Status        string             `json:"status"`
	EffectiveFrom Date               `json:"effective_from"`
	EffectiveTo   *Date              `json:"effective_to"`
	GeneralRupiah *string            `json:"general_rupiah_per_point"`
	Categories    map[string]*string `json:"categories"`
	Reason        *string            `json:"reason"`
	CreatedBy     *admin.AdminRef    `json:"created_by"`
	ApprovedBy    *admin.AdminRef    `json:"approved_by"`
	ApprovedAt    *time.Time         `json:"approved_at"`
	Approval      any                `json:"approval"`
}

func (s *Service) handleListRules(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := s.programParam(ctx, s.pool, r, false)
	if err != nil {
		return err
	}
	out, err := s.versions(ctx, s.pool, admin.PrincipalFrom(ctx), p)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// versions: versi dikelompokkan per version_no, terbaru dulu; pengajuan menunggu tampil sebagai versi PENDING.
func (s *Service) versions(ctx context.Context, q db.Q, pr *admin.Principal, p *Program) ([]versionView, error) {
	rows, err := loadRules(ctx, q, p.ID)
	if err != nil {
		return nil, err
	}
	categories, err := membercat.AllCodes(ctx, q)
	if err != nil {
		return nil, err
	}
	byNo := map[int]*versionView{}
	order := []int{}
	adminIDs := map[int64]bool{}
	approvalIDs := []int64{}
	creator := map[int]int64{}
	approvalOf := map[int]int64{}
	for _, x := range rows {
		v, ok := byNo[x.VersionNo]
		if !ok {
			v = &versionView{VersionNo: x.VersionNo, EffectiveFrom: Date{x.From}, EffectiveTo: dptr(x.To), Reason: x.Reason,
				Categories: map[string]*string{}}
			for _, c := range categories {
				v.Categories[c] = nil
			}
			byNo[x.VersionNo] = v
			order = append(order, x.VersionNo)
			creator[x.VersionNo] = x.CreatedBy
			adminIDs[x.CreatedBy] = true
			if x.ApprovalID != nil {
				approvalOf[x.VersionNo] = *x.ApprovalID
				approvalIDs = append(approvalIDs, *x.ApprovalID)
			}
		}
		pc := x.Rupiah
		if x.Category == nil {
			v.GeneralRupiah = &pc
			v.EffectiveTo = dptr(x.To)
		} else {
			v.Categories[*x.Category] = &pc
		}
	}
	// Penyetuju dan pengaju dari pengajuan (versi draf pertama tanpa pengajuan: pembuat baris).
	type appr struct {
		maker, checker int64
		at             *time.Time
	}
	apprs := map[int64]appr{}
	if len(approvalIDs) > 0 {
		rs, err := q.Query(ctx, `SELECT id, maker_admin_id, checker_admin_id, decided_at FROM approval_requests WHERE id = ANY($1)`,
			approvalIDs)
		if err != nil {
			return nil, err
		}
		for rs.Next() {
			var id int64
			var a appr
			var chk *int64
			if err := rs.Scan(&id, &a.maker, &chk, &a.at); err != nil {
				rs.Close()
				return nil, err
			}
			if chk != nil {
				a.checker = *chk
				adminIDs[*chk] = true
			}
			adminIDs[a.maker] = true
			apprs[id] = a
		}
		if err := rs.Err(); err != nil {
			return nil, err
		}
	}
	refs, err := adminRefs(ctx, q, adminIDs)
	if err != nil {
		return nil, err
	}
	today := s.today()
	out := []versionView{}
	pending, err := s.adm.PendingApproval(ctx, q, pr, "POINT_RULE_CHANGE", entityProgram, p.ID)
	if err != nil {
		return nil, err
	}
	if pending != nil {
		var pl rulePayload
		if err := s.pendingPayload(ctx, q, p.ID, &pl); err != nil {
			return nil, err
		}
		from, _ := time.Parse(time.DateOnly, pl.EffectiveFrom)
		gp := pl.GeneralRupiah
		v := versionView{VersionNo: pl.VersionNo, Status: "PENDING", EffectiveFrom: Date{from}, GeneralRupiah: &gp,
			Categories: map[string]*string{}, Reason: &pl.Reason, Approval: pending}
		for _, c := range categories {
			v.Categories[c] = pl.Categories[c]
		}
		out = append(out, v)
	}
	for i := len(order) - 1; i >= 0; i-- {
		v := byNo[order[i]]
		switch {
		case v.EffectiveFrom.After(today):
			v.Status = "SCHEDULED"
		case v.EffectiveTo != nil && !v.EffectiveTo.After(today):
			v.Status = "ENDED"
		default:
			v.Status = "ACTIVE"
		}
		if aid, ok := approvalOf[v.VersionNo]; ok {
			a := apprs[aid]
			if ref, ok := refs[a.maker]; ok {
				v.CreatedBy = &ref
			}
			if ref, ok := refs[a.checker]; ok {
				v.ApprovedBy = &ref
			}
			v.ApprovedAt = a.at
		} else if ref, ok := refs[creator[v.VersionNo]]; ok {
			v.CreatedBy = &ref
		}
		out = append(out, *v)
	}
	return out, nil
}

func (s *Service) pendingPayload(ctx context.Context, q db.Q, programID int64, v any) error {
	var raw json.RawMessage
	err := q.QueryRow(ctx, `SELECT payload FROM approval_requests WHERE status = 'PENDING' AND action_type = 'POINT_RULE_CHANGE'
		AND entity_type = $1 AND entity_id = $2`, entityProgram, programID).Scan(&raw)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, v)
}

func adminRefs(ctx context.Context, q db.Q, ids map[int64]bool) (map[int64]admin.AdminRef, error) {
	out := map[int64]admin.AdminRef{}
	if len(ids) == 0 {
		return out, nil
	}
	list := make([]int64, 0, len(ids))
	for id := range ids {
		list = append(list, id)
	}
	rs, err := q.Query(ctx, `SELECT id, public_id, name FROM admin_users WHERE id = ANY($1)`, list)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	for rs.Next() {
		var id int64
		var ref admin.AdminRef
		if err := rs.Scan(&id, &ref.ID, &ref.Name); err != nil {
			return nil, err
		}
		out[id] = ref
	}
	return out, rs.Err()
}

// handleCreateRule: A-19.2 (program berlaku → POINT_RULE_CHANGE) dan A-19.4 (program draf → versi pertama langsung).
func (s *Service) handleCreateRule(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	pr := admin.PrincipalFrom(ctx)
	var in ruleInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	f := httpx.Fields{}
	general := rupiah("general_rupiah_per_point", in.GeneralRupiah, true, f)
	all, err := membercat.List(ctx, s.pool)
	if err != nil {
		return err
	}
	cats := map[string]*string{}
	for k, v := range in.Categories {
		c := membercat.Find(all, k)
		switch {
		case c == nil:
			f.Add("categories."+k, "UNKNOWN_FIELD")
		case !c.Active && v != nil:
			f.Add("categories."+k, "CATEGORY_INACTIVE")
		}
	}
	for _, c := range membercat.Codes(all, false) {
		cats[c] = rupiah("categories."+c, in.Categories[c], false, f)
	}
	reason, code := textCode(in.Reason)
	if code != "" {
		f.Add("reason", code)
	}
	var key string
	var status int
	var out any
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		p, err := s.programParam(ctx, tx, r, true)
		if err != nil {
			return err
		}
		switch p.Status {
		case "ENDED":
			return httpx.E(409, "PROGRAM_ENDED", "program sudah berakhir")
		case "DRAFT":
			// A-19.4, keputusan desain 6: versi pertama berlaku sejak mulai program, tanpa persetujuan kedua
			// (persetujuan terjadi saat program diberlakukan). Mengirim ulang mengganti versi pertama.
			if err := draftLocked(ctx, tx, p.ID); err != nil {
				return err
			}
			if in.EffectiveFrom != nil && *in.EffectiveFrom != p.EffectiveFrom.Format(time.DateOnly) {
				f.Add("effective_from", "MUST_BE_PROGRAM_START")
			}
			if err := f.Err(); err != nil {
				return err
			}
			before, err := loadRules(ctx, tx, p.ID)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `DELETE FROM point_rule_versions WHERE program_id = $1`, p.ID); err != nil {
				return err
			}
			if err := insertVersion(ctx, tx, p.ID, 1, p.EffectiveFrom, *general, cats, nil, pr.AdminID, reason); err != nil {
				return err
			}
			if err := audit(ctx, tx, pr.AdminID, "point_rule.draft_set", entityProgram, p.PublicID.String(), nil,
				rulesSnapshot(before), map[string]any{"general_rupiah_per_point": *general, "categories": cats}); err != nil {
				return err
			}
			status = 200
			out, err = s.versions(ctx, tx, pr, p)
			return err
		}
		if key, err = requireIdem(r); err != nil {
			return err
		}
		from := (*time.Time)(nil)
		if in.EffectiveFrom == nil {
			f.Add("effective_from", "REQUIRED")
		} else {
			from = parseDate("effective_from", *in.EffectiveFrom, f)
		}
		rows, err := loadRules(ctx, tx, p.ID)
		if err != nil {
			return err
		}
		next := 1
		if from != nil {
			if from.Before(s.tomorrow()) {
				f.Add("effective_from", "MIN_TOMORROW") // PP-2
			}
			for _, x := range rows {
				if !from.After(x.From) {
					f.Add("effective_from", "NOT_AFTER_LATEST")
				}
			}
			if p.EffectiveTo != nil && from.After(*p.EffectiveTo) {
				f.Add("effective_from", "AFTER_PROGRAM_END")
			}
		}
		for _, x := range rows {
			if x.VersionNo >= next {
				next = x.VersionNo + 1
			}
		}
		if err := f.Err(); err != nil {
			return err
		}
		status = 202
		row, _, err := s.adm.CreateApproval(ctx, tx, pr, admin.ApprovalInput{ActionType: "POINT_RULE_CHANGE",
			Payload: rulePayload{ProgramID: p.PublicID.String(), VersionNo: next, EffectiveFrom: from.Format(time.DateOnly),
				GeneralRupiah: *general, Categories: cats, Reason: reason},
			Summary: "Versi aturan poin " + strconv.Itoa(next) + " " + p.Name, EntityType: entityProgram, EntityID: &p.ID,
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

func rulesSnapshot(rows []ruleRow) []map[string]any {
	out := []map[string]any{}
	for _, x := range rows {
		out = append(out, map[string]any{"version_no": x.VersionNo, "membership_category": x.Category,
			"rupiah_per_point": x.Rupiah, "effective_from": Date{x.From}, "effective_to": dptr(x.To)})
	}
	return out
}

// insertVersion menulis satu versi: baris umum dan baris kategori yang diisi.
func insertVersion(ctx context.Context, tx pgx.Tx, programID int64, no int, from time.Time, general string,
	cats map[string]*string, approvalID *int64, adminID int64, reason string) error {
	ins := `INSERT INTO point_rule_versions (program_id, version_no, membership_category, rupiah_per_point, effective_from,
		approval_request_id, created_by_admin_id, change_reason) VALUES ($1, $2, $3, $4::numeric, $5, $6, $7, $8)`
	if _, err := tx.Exec(ctx, ins, programID, no, nil, general, from, approvalID, adminID, reason); err != nil {
		return err
	}
	codes := make([]string, 0, len(cats))
	for c := range cats {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	for _, c := range codes {
		if v := cats[c]; v != nil {
			if _, err := tx.Exec(ctx, ins, programID, no, c, *v, from, approvalID, adminID, reason); err != nil {
				return err
			}
		}
	}
	return nil
}

// ---- executor POINT_RULE_CHANGE ----

type ruleExecutor struct{ s *Service }

func (e ruleExecutor) load(ctx context.Context, q db.Q, req *admin.ApprovalRow, lock bool) (*Program, *rulePayload, time.Time, error) {
	var pl rulePayload
	if err := decodePayload(req, &pl); err != nil {
		return nil, nil, time.Time{}, err
	}
	if req.EntityID == nil {
		return nil, nil, time.Time{}, errors.New("POINT_RULE_CHANGE tanpa entity_id")
	}
	from, err := time.Parse(time.DateOnly, pl.EffectiveFrom)
	if err != nil {
		return nil, nil, time.Time{}, err
	}
	cond := `p.id = $1`
	if lock {
		cond += ` FOR UPDATE`
	}
	p, err := programBy(ctx, q, cond, *req.EntityID)
	return p, &pl, from, err
}

// Execute: versi lama yang masih terbuka berakhir pada tanggal mulai versi baru (keputusan desain 2), lalu versi
// baru ditulis. Tidak ada evaluasi ulang: versi berlaku paling cepat besok, jadi belum ada DO bertanggal itu
// yang dihitung (PP-2).
func (e ruleExecutor) Execute(ctx context.Context, tx pgx.Tx, req *admin.ApprovalRow) error {
	p, pl, from, err := e.load(ctx, tx, req, true)
	if err != nil {
		return err
	}
	if p.Status != "ACTIVE" {
		return httpx.E(409, "STATE_CONFLICT", "program tidak berlaku").With("status", p.Status)
	}
	if !from.After(e.s.today()) {
		return httpx.E(422, "RULE_DATE_PASSED", "tanggal berlaku sudah tiba; ajukan versi baru")
	}
	rows, err := loadRules(ctx, tx, p.ID)
	if err != nil {
		return err
	}
	for _, x := range rows {
		if !from.After(x.From) || x.VersionNo >= pl.VersionNo {
			return httpx.E(409, "STATE_CONFLICT", "sudah ada versi yang lebih baru")
		}
	}
	if p.EffectiveTo != nil && from.After(*p.EffectiveTo) {
		return httpx.E(422, "RULE_AFTER_END", "tanggal berlaku setelah program berakhir")
	}
	if _, err := tx.Exec(ctx, `UPDATE point_rule_versions SET effective_to = $2 WHERE program_id = $1
		AND (effective_to IS NULL OR effective_to > $2)`, p.ID, from); err != nil {
		return err
	}
	if err := insertVersion(ctx, tx, p.ID, pl.VersionNo, from, pl.GeneralRupiah, pl.Categories, &req.ID,
		req.MakerID, pl.Reason); err != nil {
		return err
	}
	return audit(ctx, tx, req.MakerID, "point_rule.version_create", entityProgram, p.PublicID.String(), nil,
		rulesSnapshot(rows), map[string]any{"version_no": pl.VersionNo, "effective_from": pl.EffectiveFrom,
			"general_rupiah_per_point": pl.GeneralRupiah, "categories": pl.Categories, "approval_request_id": req.PublicID})
}

// Diff: semua kategori plus tanggal berlaku. "Sebelum" = versi yang berlaku sehari sebelum tanggal mulai versi baru.
func (e ruleExecutor) Diff(ctx context.Context, q db.Q, req *admin.ApprovalRow) ([]admin.DiffItem, error) {
	p, pl, from, err := e.load(ctx, q, req, false)
	if err != nil {
		return nil, err
	}
	rows, err := loadRules(ctx, q, p.ID)
	if err != nil {
		return nil, err
	}
	categories, err := membercat.AllCodes(ctx, q)
	if err != nil {
		return nil, err
	}
	cur := map[string]any{"general_rupiah_per_point": nil}
	for _, c := range categories {
		cur[c] = nil
	}
	var curFrom any
	curNo := 0
	for _, x := range rows {
		if x.From.Before(from) && x.VersionNo >= curNo {
			if x.VersionNo > curNo {
				curNo = x.VersionNo
				cur = map[string]any{"general_rupiah_per_point": nil}
				for _, c := range categories {
					cur[c] = nil
				}
			}
			if x.Category == nil {
				cur["general_rupiah_per_point"] = x.Rupiah
				curFrom = Date{x.From}
			} else {
				cur[*x.Category] = x.Rupiah
			}
		}
	}
	out := []admin.DiffItem{{Field: "effective_from", Before: curFrom, After: pl.EffectiveFrom},
		{Field: "general_rupiah_per_point", Before: cur["general_rupiah_per_point"], After: pl.GeneralRupiah}}
	for _, c := range categories {
		var after any
		if v := pl.Categories[c]; v != nil {
			after = *v
		}
		out = append(out, admin.DiffItem{Field: "categories." + c, Before: cur[c], After: after})
	}
	return out, nil
}

// dueRule: tanggal yang membuat pengajuan POINT_RULE_CHANGE lewat (I3b-5).
func dueRule(payload []byte) *time.Time {
	var pl rulePayload
	if json.Unmarshal(payload, &pl) != nil {
		return nil
	}
	t, err := time.Parse(time.DateOnly, pl.EffectiveFrom)
	if err != nil {
		return nil
	}
	return &t
}
