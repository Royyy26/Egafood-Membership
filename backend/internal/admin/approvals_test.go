package admin

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

// fakeExecutor mencatat eksekusi; fail = true meniru validasi ulang yang menolak saat eksekusi.
type fakeExecutor struct {
	runs int
	fail bool
}

func (f *fakeExecutor) Execute(ctx context.Context, tx pgx.Tx, req *ApprovalRow) error {
	if f.fail {
		return httpx.ErrConflict("data berubah sejak diajukan")
	}
	f.runs++
	return nil
}

func (f *fakeExecutor) Diff(context.Context, db.Q, *ApprovalRow) ([]DiffItem, error) {
	return []DiffItem{{Field: "integration_status", Before: "INACTIVE", After: "ACTIVE"}}, nil
}

func TestApprovalEngine(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	exec := &fakeExecutor{}
	if err := e.svc.RegisterExecutor("DATABASE_ACTIVATION", exec); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.RegisterExecutor("TIDAK_ADA", exec); err == nil {
		t.Fatal("action_type di luar katalog harus ditolak")
	}
	dbA, _ := e.seedDatabase()
	dbB, _ := e.seedDatabase()

	maker := e.seedAdmin([]string{"approvals:view", "accurate.databases:configure", "accurate.databases:approve"}, true)
	checker := e.seedAdmin([]string{"approvals:view", "accurate.databases:approve"}, true)
	noPerm := e.seedAdmin([]string{"approvals:view"}, true)
	outScope := e.seedAdmin([]string{"approvals:view", "accurate.databases:approve"}, false, dbB)
	mt, _ := e.login(maker)
	ct, _ := e.login(checker)
	nt, _ := e.login(noPerm)
	ot, _ := e.login(outScope)

	mp, err := e.svc.loadPrincipal(ctx, maker.PublicID, sessionOf(t, e, maker.ID))
	if err != nil {
		t.Fatal(err)
	}
	create := func(key string, payload any) (*ApprovalRow, bool, error) {
		var row *ApprovalRow
		var created bool
		err := db.InTx(ctx, e.svc.pool, func(tx pgx.Tx) error {
			var err error
			row, created, err = e.svc.CreateApproval(ctx, tx, mp, ApprovalInput{ActionType: "DATABASE_ACTIVATION",
				Payload: payload, Summary: "Aktifkan database uji", EntityType: "accurate_database", EntityID: &dbA,
				DBID: &dbA, IdempotencyKey: key})
			return err
		})
		return row, created, err
	}
	key := uniq("idem-key-")
	a1, created, err := create(key, map[string]any{"sync_interval_minutes": 60})
	if err != nil || !created {
		t.Fatalf("buat pengajuan: %v %v", created, err)
	}
	// Kunci sama, isi sama → pengajuan yang sama.
	a2, created, err := create(key, map[string]any{"sync_interval_minutes": 60})
	if err != nil || created || a2.ID != a1.ID {
		t.Fatalf("idempotensi: %v %v", created, err)
	}
	// Kunci sama, isi beda → 422.
	if _, _, err := create(key, map[string]any{"sync_interval_minutes": 30}); errCode(err) != "IDEMPOTENCY_KEY_REUSED" {
		t.Fatalf("harap IDEMPOTENCY_KEY_REUSED, dapat %v", err)
	}
	// Pengajuan kedua untuk data yang sama selagi yang pertama PENDING → 409.
	if _, _, err := create(uniq("idem-key-"), map[string]any{"sync_interval_minutes": 60}); errCode(err) != "APPROVAL_ALREADY_PENDING" {
		t.Fatalf("harap APPROVAL_ALREADY_PENDING, dapat %v", err)
	}

	id := a1.PublicID.String()
	r := e.do("GET", "/admin/approvals/"+id, ct, nil)
	e.expect(r, 200, "")
	if r.data()["can_decide"] != true || r.data()["diff"] == nil {
		t.Fatalf("checker harus bisa memutuskan dan melihat diff: %s", r.Raw)
	}
	r = e.do("GET", "/admin/approvals/"+id, mt, nil)
	if r.data()["can_decide"] != false {
		t.Fatal("maker tidak boleh can_decide")
	}
	e.expect(e.do("GET", "/admin/approvals/"+id, nt, nil), 404, "NOT_FOUND") // tanpa izin checker
	e.expect(e.do("GET", "/admin/approvals/"+id, ot, nil), 404, "NOT_FOUND") // di luar data scope
	e.expect(e.do("POST", "/admin/approvals/"+id+"/approve", ot, nil), 404, "NOT_FOUND")
	e.expect(e.do("POST", "/admin/approvals/"+id+"/approve", mt, nil), 403, "MAKER_CANNOT_APPROVE")
	e.expect(e.do("POST", "/admin/approvals/"+id+"/reject", ct, map[string]any{"note": "abc"}), 422, "VALIDATION_FAILED")
	e.expect(e.do("POST", "/admin/approvals/"+id+"/cancel", ct, nil), 403, "FORBIDDEN")

	// Executor menolak saat eksekusi → transaksi dibatalkan, pengajuan tetap PENDING.
	exec.fail = true
	e.expect(e.do("POST", "/admin/approvals/"+id+"/approve", ct, nil), 409, "STATE_CONFLICT")
	var status string
	_ = e.svc.pool.QueryRow(ctx, `SELECT status FROM approval_requests WHERE id = $1`, a1.ID).Scan(&status)
	if status != "PENDING" {
		t.Fatalf("gagal eksekusi harus rollback, status %s", status)
	}
	exec.fail = false

	r = e.do("POST", "/admin/approvals/"+id+"/approve", ct, map[string]any{"note": "sesuai"})
	e.expect(r, 200, "")
	if r.data()["status"] != "EXECUTED" || exec.runs != 1 || r.data()["checker"] == nil {
		t.Fatalf("eksekusi: %d %s", exec.runs, r.Raw)
	}
	e.expect(e.do("POST", "/admin/approvals/"+id+"/approve", ct, nil), 409, "STATE_CONFLICT")

	// Setelah selesai, pengajuan baru untuk data yang sama boleh dibuat; maker bisa membatalkan.
	a3, _, err := create(uniq("idem-key-"), map[string]any{"sync_interval_minutes": 15})
	if err != nil {
		t.Fatal(err)
	}
	r = e.do("POST", "/admin/approvals/"+a3.PublicID.String()+"/cancel", mt, nil)
	e.expect(r, 200, "")
	if r.data()["status"] != "CANCELLED" || r.data()["checker"] != nil {
		t.Fatalf("batal: %s", r.Raw)
	}

	// Daftar: checker melihat, admin tanpa izin checker tidak; filter mine.
	r = e.do("GET", "/admin/approvals?action_type=DATABASE_ACTIVATION", nt, nil)
	e.expect(r, 200, "")
	for _, x := range r.list() {
		if x.(map[string]any)["id"] == id {
			t.Fatal("pengajuan bocor ke admin tanpa izin checker")
		}
	}
	r = e.do("GET", "/admin/approvals?mine=true", mt, nil)
	e.expect(r, 200, "")
	if len(r.list()) != 2 {
		t.Fatalf("maker harus melihat 2 pengajuannya, dapat %d", len(r.list()))
	}
	e.expect(e.do("GET", "/admin/approvals?status=SALAH", mt, nil), 422, "VALIDATION_FAILED")

	var audits int
	_ = e.svc.pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE entity_type = 'approval_request'
		AND entity_id IN ($1, $2)`, id, a3.PublicID.String()).Scan(&audits)
	if audits != 4 { // create, execute, create, cancel
		t.Errorf("audit approval harap 4, dapat %d", audits)
	}
}

func sessionOf(t *testing.T, e *env, adminID int64) uuid.UUID {
	t.Helper()
	var sid uuid.UUID
	if err := e.svc.pool.QueryRow(context.Background(), `SELECT public_id FROM admin_sessions
		WHERE admin_user_id = $1 AND revoked_at IS NULL ORDER BY id DESC LIMIT 1`, adminID).Scan(&sid); err != nil {
		t.Fatal(err)
	}
	return sid
}

func errCode(err error) string {
	if he, ok := err.(*httpx.Error); ok {
		return he.Code
	}
	return ""
}

func TestSettings(t *testing.T) {
	e := newEnv(t)
	a := e.seedAdmin([]string{"settings:view", "settings:edit"}, true)
	tok, _ := e.login(a)

	r := e.do("GET", "/admin/settings", tok, nil)
	e.expect(r, 200, "")
	if len(r.list()) != 29 {
		t.Fatalf("harap 29 kunci (dokumen 18 §6 + dokumen 20 §7 + RAL-3 dokumen 23 + I4a-1 dokumen 34 + HD-7 dokumen 35 + I5-6 dokumen 37 + I7-4/I7-5 dokumen 44 + V4-4 dokumen 48), dapat %d", len(r.list()))
	}
	e.expect(e.do("PUT", "/admin/settings/tidak.ada", tok, map[string]any{"value": 1}), 404, "NOT_FOUND")
	e.expect(e.do("PUT", "/admin/settings/otp.max_attempts", tok, map[string]any{"value": "lima"}), 422, "VALIDATION_FAILED")
	e.expect(e.do("PUT", "/admin/settings/otp.max_attempts", tok, map[string]any{"value": 0}), 422, "VALIDATION_FAILED")
	e.expect(e.do("PUT", "/admin/settings/mapping.auto_link_enabled", tok, map[string]any{"value": 1}), 422, "VALIDATION_FAILED")
	r = e.do("PUT", "/admin/settings/otp.max_attempts", tok, map[string]any{"value": 5})
	e.expect(r, 200, "")
	if r.data()["is_set"] != true || r.data()["value"] != float64(5) || r.data()["updated_by"] == nil {
		t.Fatalf("setelan tersimpan salah: %s", r.Raw)
	}
	if d := r.data(); d["type"] != "integer" || d["min"] != float64(1) || d["max"] != float64(20) {
		t.Fatalf("metadata tipe salah: %s", r.Raw)
	}
	for _, x := range e.do("GET", "/admin/settings", tok, nil).list() {
		m := x.(map[string]any)
		switch m["key"] {
		case "mapping.auto_link_enabled":
			if m["type"] != "boolean" || m["min"] != nil {
				t.Fatalf("boolean: %v", m)
			}
		case "membership.number_format":
			if m["type"] != "string" || m["max_length"] != float64(60) {
				t.Fatalf("string: %v", m)
			}
		}
	}
	var v int
	if err := RequireSetting(context.Background(), e.svc.pool, "otp.max_attempts", &v); err != nil || v != 5 {
		t.Fatalf("RequireSetting: %d %v", v, err)
	}
	if err := RequireSetting(context.Background(), e.svc.pool, "kunci.belum_ada", &v); errCode(err) != "SETTING_REQUIRED" {
		t.Fatalf("harap SETTING_REQUIRED, dapat %v", err)
	}
	e.expect(e.do("GET", "/admin/reason-codes?context=SALAH", tok, nil), 422, "VALIDATION_FAILED")
	e.expect(e.do("GET", "/admin/reason-codes?context=MAPPING_REJECTION", tok, nil), 200, "")
}
