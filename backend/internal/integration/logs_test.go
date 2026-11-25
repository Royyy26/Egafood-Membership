package integration

import (
	"context"
	"strings"
	"testing"
	"time"

	"egafood-membership/backend/internal/integration/accurate"
	"egafood-membership/backend/internal/integration/accurate/fixture"
)

// Uji layar A-26–A-28 (dokumen 23, RAL-1–RAL-9).

var logPerms = append([]string{"sync_logs:view", "sync_logs:sync"}, allPerms...)

const logBase = "/admin/integrations/accurate"

func (e *env) audits(action string) int64 {
	e.t.Helper()
	return e.one(`SELECT count(*) FROM audit_logs WHERE action = $1 AND occurred_at > now() - interval '10 minutes'
		AND (accurate_database_id IS NULL OR accurate_database_id = ANY($2))`, action, e.allDBIDs())
}

// allDBIDs: ID internal semua database data contoh uji ini (membatasi hitungan audit ke uji ini).
func (e *env) allDBIDs() []int64 {
	e.t.Helper()
	rows, err := e.pool.Query(context.Background(), `SELECT id FROM accurate_databases WHERE accurate_db_id = ANY($1)`,
		func() []int64 {
			var out []int64
			for _, v := range e.dbID {
				out = append(out, v)
			}
			return out
		}())
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		_ = rows.Scan(&id)
		out = append(out, id)
	}
	return out
}

func TestSyncLogsErrorsRetryIgnore(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	adminID, tok := e.seedAdmin(logPerms, true)
	_, viewer := e.seedAdmin([]string{"sync_logs:view"}, true)
	e.connect(tok)
	ci := e.activate(aCipta)
	eg := e.activate(aEgafood)
	_, ciPub := e.db(aCipta)
	_, egPub := e.db(aEgafood)
	_, scoped := e.seedAdmin(logPerms, false, eg)

	// Satu DO rusak → run PARTIAL, error tercatat dengan payload mentah (RAL-5).
	e.fx.Mutate(func(x *fixture.Dataset) { x.Databases[0].DeliveryOrders[1].TransDate = "23-11-2026" })
	if err := e.s.SyncEntity(ctx, ci, accurate.DeliveryOrder, "MANUAL", nil); err != nil {
		t.Fatal(err)
	}
	if err := e.s.SyncEntity(ctx, ci, accurate.Customer, "SCHEDULED", nil); err != nil {
		t.Fatal(err)
	}
	if n := e.one(`SELECT count(*) FROM sync_record_errors WHERE accurate_database_id = $1 AND raw_document_id IS NOT NULL`, ci); n != 1 {
		t.Fatalf("error dokumen harus menyimpan payload mentah, dapat %d", n)
	}

	// ---- daftar job ----
	runs := e.do("GET", logBase+"/sync-runs?database_id="+ciPub.String()+"&entity=DELIVERY_ORDER", viewer, nil)
	e.expect(runs, 200, "")
	if len(runs.list()) != 1 {
		t.Fatalf("run DO: %s", runs.Raw)
	}
	run := runs.list()[0].(map[string]any)
	if run["status"] != "PARTIAL" || run["failed_count"].(float64) != 1 || run["trigger_type"] != "MANUAL" {
		t.Fatalf("run: %v", run)
	}
	all := e.do("GET", logBase+"/sync-runs?database_id="+ciPub.String()+"&limit=1", viewer, nil)
	e.expect(all, 200, "")
	cur, _ := all.Body["meta"].(map[string]any)["next_cursor"].(string)
	if len(all.list()) != 1 || cur == "" {
		t.Fatalf("halaman pertama harus punya next_cursor: %s", all.Raw)
	}
	next := e.do("GET", logBase+"/sync-runs?database_id="+ciPub.String()+"&limit=1&cursor="+cur, viewer, nil)
	e.expect(next, 200, "")
	if len(next.list()) != 1 || next.list()[0].(map[string]any)["id"] == all.list()[0].(map[string]any)["id"] {
		t.Fatalf("halaman kedua: %s", next.Raw)
	}
	e.expect(e.do("GET", logBase+"/sync-runs?entity=FOO", viewer, nil), 422, "VALIDATION_FAILED")
	e.expect(e.do("GET", logBase+"/sync-runs?from=kemarin", viewer, nil), 422, "VALIDATION_FAILED")
	e.expect(e.do("GET", logBase+"/sync-runs?database_id=bukan-uuid", viewer, nil), 422, "VALIDATION_FAILED")

	one := e.do("GET", logBase+"/sync-runs/"+run["id"].(string), viewer, nil)
	e.expect(one, 200, "")
	if errs, _ := one.data()["errors"].([]any); len(errs) != 1 {
		t.Fatalf("detail run harus memuat errornya: %s", one.Raw)
	}

	// ---- daftar error ----
	errs := e.do("GET", logBase+"/sync-errors?database_id="+ciPub.String(), viewer, nil)
	e.expect(errs, 200, "")
	if len(errs.list()) != 1 || errs.Body["meta"].(map[string]any)["total"].(float64) != 1 {
		t.Fatalf("error terbuka: %s", errs.Raw)
	}
	e1 := errs.list()[0].(map[string]any)
	if e1["error_code"] != "INVALID_DATE" || e1["has_payload"] != true || e1["can_retry"] != true || e1["status"] != "OPEN" ||
		e1["entity"] != "DELIVERY_ORDER" {
		t.Fatalf("error: %v", e1)
	}
	e1ID := e1["id"].(string)

	// Cakupan data: admin tanpa akses ke database tidak melihat run/error/payload-nya.
	sc := e.do("GET", logBase+"/sync-errors", scoped, nil)
	e.expect(sc, 200, "")
	if len(sc.list()) != 0 {
		t.Fatalf("admin bercakupan melihat error database lain: %s", sc.Raw)
	}
	e.expect(e.do("GET", logBase+"/sync-runs/"+run["id"].(string), scoped, nil), 404, "")
	e.expect(e.do("GET", logBase+"/sync-errors/"+e1ID+"/payload", scoped, nil), 404, "")
	if sr := e.do("GET", logBase+"/sync-runs?database_id="+egPub.String(), scoped, nil); len(sr.list()) != 0 {
		t.Fatalf("database tanpa run: %s", sr.Raw)
	}

	// ---- payload: hanya sync_logs:sync, setiap pembukaan diaudit ----
	e.expect(e.do("GET", logBase+"/sync-errors/"+e1ID+"/payload", viewer, nil), 403, "")
	pl := e.do("GET", logBase+"/sync-errors/"+e1ID+"/payload", tok, nil)
	e.expect(pl, 200, "")
	if !strings.Contains(string(pl.Raw), "23-11-2026") || pl.data()["source"] == nil {
		t.Fatalf("payload: %s", pl.Raw)
	}
	if n := e.audits("sync_error.payload_view"); n != 1 {
		t.Fatalf("audit payload %d", n)
	}

	// ---- coba ulang ----
	e.expect(e.do("POST", logBase+"/sync-errors/"+e1ID+"/retry", viewer, nil, "Idempotency-Key", uniq("idem-key-")), 403, "")
	e.expect(e.do("POST", logBase+"/sync-errors/"+e1ID+"/retry", tok, nil), 422, "VALIDATION_FAILED")
	// IL-11: kunci 16–100 karakter sesuai kontrak.
	e.expect(e.do("POST", logBase+"/sync-errors/"+e1ID+"/retry", tok, nil, "Idempotency-Key", "kunci-pendek-01"), 422, "VALIDATION_FAILED")
	e.expect(e.do("POST", logBase+"/sync-errors/"+e1ID+"/retry", tok, nil, "Idempotency-Key", strings.Repeat("k", 101)), 422, "VALIDATION_FAILED")
	key := uniq("idem-key-")
	rt := e.do("POST", logBase+"/sync-errors/"+e1ID+"/retry", tok, nil, "Idempotency-Key", key)
	e.expect(rt, 202, "")
	if rt.data()["queued"] != true {
		t.Fatalf("retry: %s", rt.Raw)
	}
	e.expect(e.do("POST", logBase+"/sync-errors/"+e1ID+"/retry", tok, nil, "Idempotency-Key", key), 202, "")
	var e1Int int64
	if err := e.pool.QueryRow(ctx, `SELECT id FROM sync_record_errors WHERE accurate_database_id = $1`, ci).Scan(&e1Int); err != nil {
		t.Fatal(err)
	}
	if n := e.one(`SELECT count(*) FROM river_job WHERE kind = 'accurate.retry_document' AND (args->>'error_id')::bigint = $1`,
		e1Int); n != 1 {
		t.Fatalf("job retry %d, harap 1 (klik ganda tidak menambah job)", n)
	}
	cursor := func() string {
		var v string
		if err := e.pool.QueryRow(ctx, `SELECT concat(watermark_last_update, '|', last_run_id, '|', updated_at) FROM sync_cursors
			WHERE accurate_database_id = $1 AND entity = 'DELIVERY_ORDER'`, ci).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	cursorBefore := cursor()

	// Dokumen masih rusak → error lama RETRIED, error baru OPEN di run MANUAL baru.
	if err := e.s.RetryDocument(ctx, e1Int, adminID); err != nil {
		t.Fatal(err)
	}
	if n := e.one(`SELECT count(*) FROM sync_record_errors WHERE id = $1 AND status = 'RETRIED' AND resolved_by_admin_id = $2`,
		e1Int, adminID); n != 1 {
		t.Fatal("error lama harus RETRIED")
	}
	var e2Int int64
	if err := e.pool.QueryRow(ctx, `SELECT id FROM sync_record_errors WHERE accurate_database_id = $1 AND status = 'OPEN'`,
		ci).Scan(&e2Int); err != nil {
		t.Fatalf("error baru: %v", err)
	}
	if n := e.one(`SELECT count(*) FROM sync_runs r JOIN sync_record_errors x ON x.sync_run_id = r.id
		WHERE x.id = $1 AND r.trigger_type = 'MANUAL' AND r.triggered_by_admin_id = $2`, e2Int, adminID); n != 1 {
		t.Fatal("error baru harus berada di run MANUAL milik admin")
	}
	e.expect(e.do("POST", logBase+"/sync-errors/"+e1ID+"/retry", tok, nil, "Idempotency-Key", uniq("idem-key-")), 409, "STATE_CONFLICT")

	// Dokumen sudah diperbaiki di Accurate → RESOLVED, DO masuk, cursor tidak bergeser (RAL-4).
	e.fx.Mutate(func(x *fixture.Dataset) { x.Databases[0].DeliveryOrders[1].TransDate = "2026-11-23" })
	if err := e.s.RetryDocument(ctx, e2Int, adminID); err != nil {
		t.Fatal(err)
	}
	if n := e.one(`SELECT count(*) FROM sync_record_errors WHERE id = $1 AND status = 'RESOLVED'`, e2Int); n != 1 {
		t.Fatal("error harus RESOLVED")
	}
	if n := e.one(`SELECT count(*) FROM delivery_orders WHERE accurate_database_id = $1`, ci); n != 5 {
		t.Fatalf("DO setelah retry %d, harap 5", n)
	}
	if cursor() != cursorBefore {
		t.Fatal("retry satu dokumen tidak boleh menggeser cursor (RAL-4)")
	}
	if n := e.audits("sync_error.retry_result"); n != 2 {
		t.Fatalf("audit hasil retry %d", n)
	}

	// ---- Customer: tidak bisa dicoba ulang (RAL-6), bisa diabaikan dengan alasan ----
	var runID int64
	_ = e.pool.QueryRow(ctx, `SELECT id FROM sync_runs WHERE accurate_database_id = $1 AND entity = 'CUSTOMER' LIMIT 1`, ci).Scan(&runID)
	var e3Int int64
	if err := e.pool.QueryRow(ctx, `INSERT INTO sync_record_errors (sync_run_id, accurate_database_id, entity, accurate_id, error_code, message)
		VALUES ($1, $2, 'CUSTOMER', 999001, 'INVALID_PHONE', 'nomor telepon tidak valid') RETURNING id`, runID, ci).Scan(&e3Int); err != nil {
		t.Fatal(err)
	}
	e3ID := e.s.errIDs.UUID(e3Int).String()
	l := e.do("GET", logBase+"/sync-errors?entity=CUSTOMER&database_id="+ciPub.String(), viewer, nil)
	if len(l.list()) != 1 || l.list()[0].(map[string]any)["can_retry"] != false || l.list()[0].(map[string]any)["has_payload"] != false {
		t.Fatalf("error customer: %s", l.Raw)
	}
	e.expect(e.do("POST", logBase+"/sync-errors/"+e3ID+"/retry", tok, nil, "Idempotency-Key", uniq("idem-key-")), 422, "VALIDATION_FAILED")
	e.expect(e.do("GET", logBase+"/sync-errors/"+e3ID+"/payload", tok, nil), 404, "")
	e.expect(e.do("POST", logBase+"/sync-errors/"+e3ID+"/ignore", tok, map[string]any{}), 422, "VALIDATION_FAILED")
	e.expect(e.do("POST", logBase+"/sync-errors/"+e3ID+"/ignore", tok, map[string]any{"reason": "ok"}), 422, "VALIDATION_FAILED")
	e.expect(e.do("POST", logBase+"/sync-errors/"+e3ID+"/ignore", viewer, map[string]any{"reason": "customer uji internal"}), 403, "")
	ig := e.do("POST", logBase+"/sync-errors/"+e3ID+"/ignore", tok, map[string]any{"reason": "customer uji internal"})
	e.expect(ig, 200, "")
	if ig.data()["status"] != "IGNORED" || ig.data()["resolution_note"] != "customer uji internal" || ig.data()["resolved_by"] == nil {
		t.Fatalf("abaikan: %s", ig.Raw)
	}
	e.expect(e.do("POST", logBase+"/sync-errors/"+e3ID+"/ignore", tok, map[string]any{"reason": "customer uji internal"}), 409, "STATE_CONFLICT")
	if n := e.audits("sync_error.ignore"); n != 1 {
		t.Fatalf("audit abaikan %d", n)
	}

	open := e.do("GET", logBase+"/sync-errors?database_id="+ciPub.String(), viewer, nil)
	if open.Body["meta"].(map[string]any)["total"].(float64) != 0 {
		t.Fatalf("tidak boleh ada error terbuka: %s", open.Raw)
	}
	ign := e.do("GET", logBase+"/sync-errors?status=IGNORED&database_id="+ciPub.String(), viewer, nil)
	if len(ign.list()) != 1 {
		t.Fatalf("filter IGNORED: %s", ign.Raw)
	}
	e.expect(e.do("GET", logBase+"/sync-errors?status=BARU", viewer, nil), 422, "VALIDATION_FAILED")
}

func TestAccountDisconnectAndSingleAccount(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_, maker := e.seedAdmin(logPerms, true)
	_, checker := e.seedAdmin(logPerms, true)
	acc := e.connect(maker)
	ci := e.activate(aCipta)
	_, ciPub := e.db(aCipta)

	// Status akun (A-26.1): cukup accurate.account:view atau accurate.databases:view.
	_, accView := e.seedAdmin([]string{"accurate.account:view"}, true)
	_, none := e.seedAdmin([]string{"sync_logs:view"}, true)
	e.expect(e.do("GET", logBase+"/status", accView, nil), 200, "")
	e.expect(e.do("GET", logBase+"/status", none, nil), 403, "")
	st := e.do("GET", logBase+"/status", maker, nil)
	e.expect(st, 200, "")
	var mine map[string]any
	for _, a := range st.list() {
		if m := a.(map[string]any); m["connection_status"] == "CONNECTED" {
			mine = m
		}
	}
	if mine == nil || mine["connected_by"] == nil || mine["database_count"].(map[string]any)["active"].(float64) != 1 {
		t.Fatalf("status akun: %s", st.Raw)
	}
	accPub := mine["id"].(string)
	email, _ := mine["user_email"].(string)
	confirm := email
	if confirm == "" {
		confirm = ConfirmWord
	}

	// Error terbuka untuk uji retry setelah akun diputus.
	e.fx.Mutate(func(x *fixture.Dataset) { x.Databases[0].DeliveryOrders[1].TransDate = "23-11-2026" })
	if err := e.s.SyncEntity(ctx, ci, accurate.DeliveryOrder, "MANUAL", nil); err != nil {
		t.Fatal(err)
	}
	var errInt int64
	_ = e.pool.QueryRow(ctx, `SELECT id FROM sync_record_errors WHERE accurate_database_id = $1`, ci).Scan(&errInt)
	errID := e.s.errIDs.UUID(errInt).String()

	// Putuskan: konfirmasi dan alasan wajib, lalu maker-checker (RAL-2).
	body := map[string]any{"account_id": accPub, "confirm": "salah@contoh", "reason": "ganti akun integrasi"}
	r := e.do("POST", logBase+"/disconnect", maker, body, "Idempotency-Key", uniq("idem-key-"))
	e.expect(r, 422, "VALIDATION_FAILED")
	body["confirm"], body["reason"] = strings.ToUpper(confirm), "x"
	e.expect(e.do("POST", logBase+"/disconnect", maker, body, "Idempotency-Key", uniq("idem-key-")), 422, "VALIDATION_FAILED")
	body["reason"] = "ganti akun integrasi"
	r = e.do("POST", logBase+"/disconnect", maker, body, "Idempotency-Key", uniq("idem-key-"))
	e.expect(r, 202, "")
	apID := r.data()["id"].(string)
	st = e.do("GET", logBase+"/status", maker, nil)
	for _, a := range st.list() {
		if m := a.(map[string]any); m["id"] == accPub && m["pending_approval"] == nil {
			t.Fatalf("status harus menampilkan pengajuan: %s", st.Raw)
		}
	}
	e.expect(e.do("POST", "/admin/approvals/"+apID+"/approve", maker, map[string]any{}), 403, "")
	e.expect(e.do("POST", "/admin/approvals/"+apID+"/approve", checker, map[string]any{"note": "ok"}), 200, "")

	if n := e.one(`SELECT count(*) FROM accurate_accounts WHERE id = $1 AND connection_status = 'DISCONNECTED'
		AND access_token_enc IS NULL AND refresh_token_enc IS NULL`, acc); n != 1 {
		t.Fatal("akun harus terputus dan token terhapus")
	}
	if n := e.one(`SELECT count(*) FROM accurate_databases WHERE accurate_account_id = $1 AND session_enc IS NOT NULL`, acc); n != 0 {
		t.Fatal("sesi database harus terhapus")
	}
	if n := e.one(`SELECT count(*) FROM accurate_databases WHERE id = $1 AND integration_status = 'ACTIVE'`, ci); n != 1 {
		t.Fatal("status aktif database tidak berubah saat akun diputus")
	}
	if n := e.audits("accurate_account.disconnect"); n < 1 {
		t.Fatal("audit pemutusan")
	}
	e.expect(e.do("POST", logBase+"/databases/"+ciPub.String()+"/sync", maker, nil), 409, "ACCURATE_DISCONNECTED")
	e.expect(e.do("POST", logBase+"/sync-errors/"+errID+"/retry", maker, nil, "Idempotency-Key", uniq("idem-key-")), 409, "ACCURATE_DISCONNECTED")
	e.expect(e.do("POST", logBase+"/disconnect", maker, body, "Idempotency-Key", uniq("idem-key-")), 409, "STATE_CONFLICT")

	// Akun baru boleh setelah akun lama diputus; database pindah ke akun baru.
	newUser := uniq("user-")
	e.fx.Mutate(func(x *fixture.Dataset) { x.Account.UserID = newUser })
	acc2 := e.connect(maker)
	if acc2 == acc {
		t.Fatal("akun baru harus baris baru")
	}
	if n := e.one(`SELECT count(*) FROM accurate_databases WHERE id = $1 AND accurate_account_id = $2`, ci, acc2); n != 1 {
		t.Fatal("database harus pindah ke akun baru")
	}

	// Akun ketiga ditolak selama akun kedua terhubung (RAL-1).
	e.fx.Mutate(func(x *fixture.Dataset) { x.Account.UserID = uniq("user-") })
	c := e.do("POST", logBase+"/connect", maker, nil)
	u := c.data()["authorize_url"].(string)
	cb := e.do("GET", logBase+"/oauth/callback"+u[strings.Index(u, "?"):], "", nil)
	if cb.Status != 302 || !strings.HasSuffix(cb.Header.Get("Location"), "akun=akun-berbeda") {
		t.Fatalf("callback akun berbeda: %d %s", cb.Status, cb.Header.Get("Location"))
	}
	if n := e.one(`SELECT count(*) FROM accurate_accounts WHERE accurate_user_id = $1`, e.fx.UserID()); n != 0 {
		t.Fatal("akun berbeda tidak boleh tersimpan")
	}
	if n := e.one(`SELECT count(*) FROM audit_logs WHERE action = 'accurate_account.connect_rejected'
		AND occurred_at > now() - interval '1 minute'`); n < 1 {
		t.Fatal("penolakan harus diaudit")
	}
	if n := e.one(`SELECT count(*) FROM accurate_accounts WHERE id = $1 AND connection_status = 'CONNECTED'`, acc2); n != 1 {
		t.Fatal("akun kedua tetap terhubung")
	}
}

func TestDatabaseSchedule(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_, tok := e.seedAdmin(logPerms, true)
	_, viewer := e.seedAdmin([]string{"accurate.databases:view"}, true)
	e.connect(tok)
	ci := e.activate(aCipta)
	_, ciPub := e.db(aCipta)
	_, baruPub := e.db(aBaru)
	path := logBase + "/databases/" + ciPub.String() + "/schedule"

	e.expect(e.do("PATCH", path, viewer, map[string]any{"sync_interval_minutes": 30, "reason": "beban server"}), 403, "")
	e.expect(e.do("PATCH", path, tok, map[string]any{"sync_interval_minutes": 5, "reason": "beban server"}), 422, "VALIDATION_FAILED")
	e.expect(e.do("PATCH", path, tok, map[string]any{"sync_interval_minutes": 20000, "reason": "beban server"}), 422, "VALIDATION_FAILED")
	e.expect(e.do("PATCH", path, tok, map[string]any{"sync_interval_minutes": 30}), 422, "VALIDATION_FAILED")
	e.expect(e.do("PATCH", logBase+"/databases/"+baruPub.String()+"/schedule", tok,
		map[string]any{"sync_interval_minutes": 30, "reason": "beban server"}), 409, "STATE_CONFLICT")
	r := e.do("PATCH", path, tok, map[string]any{"sync_interval_minutes": 30, "reason": "beban server"})
	e.expect(r, 200, "")
	if n := e.one(`SELECT sync_interval_minutes FROM accurate_databases WHERE id = $1`, ci); n != 30 {
		t.Fatalf("interval %d", n)
	}
	if n := e.audits("accurate_database.schedule"); n != 1 {
		t.Fatalf("audit jadwal %d", n)
	}

	// Batas minimum belum diisi → SETTING_REQUIRED (tanpa nilai bawaan tersembunyi).
	if _, err := e.pool.Exec(ctx, `DELETE FROM system_settings WHERE key = 'sync.min_interval_minutes'`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = e.pool.Exec(context.Background(), `INSERT INTO system_settings (key, value) VALUES ('sync.min_interval_minutes', '15')
			ON CONFLICT (key) DO NOTHING`)
	})
	e.expect(e.do("PATCH", path, tok, map[string]any{"sync_interval_minutes": 30, "reason": "beban server"}), 409, "SETTING_REQUIRED")
}

// A-28.3: satu error terbuka per dokumen. Run berikutnya yang menemui dokumen rusak yang sama menandai error lama
// RETRIED (tanpa admin); Coba ulang yang gagal lagi tetap mencatat admin yang memintanya.
func TestOneOpenErrorPerDocument(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	adminID, tok := e.seedAdmin(logPerms, true)
	e.connect(tok)
	ci := e.activate(aCipta)
	e.s.SetClock(func() time.Time { return time.Date(2026, 11, 24, 10, 0, 0, 0, time.UTC) })
	defer e.s.SetClock(time.Now)

	// Tanggal rusak yang tetap masuk rentang rekonsiliasi data contoh (perbandingan teks).
	e.fx.Mutate(func(x *fixture.Dataset) { x.Databases[0].DeliveryOrders[1].TransDate = "2026-11-23x" })
	t.Cleanup(func() {
		e.fx.Mutate(func(x *fixture.Dataset) { x.Databases[0].DeliveryOrders[1].TransDate = "2026-11-23" })
	})
	if err := e.s.SyncEntity(ctx, ci, accurate.DeliveryOrder, "MANUAL", nil); err != nil {
		t.Fatal(err)
	}
	count := func(status string) int64 {
		return e.one(`SELECT count(*) FROM sync_record_errors WHERE accurate_database_id = $1 AND status = $2`, ci, status)
	}
	if count("OPEN") != 1 {
		t.Fatalf("error terbuka setelah run pertama: %d", count("OPEN"))
	}
	first := e.one(`SELECT id FROM sync_record_errors WHERE accurate_database_id = $1 AND status = 'OPEN'`, ci)

	// Rekonsiliasi membaca dokumen yang sama lagi.
	if err := e.s.Reconcile(ctx, ci, 30); err != nil {
		t.Fatal(err)
	}
	if count("OPEN") != 1 || count("RETRIED") != 1 {
		t.Fatalf("setelah rekonsiliasi: OPEN %d, RETRIED %d", count("OPEN"), count("RETRIED"))
	}
	if n := e.one(`SELECT count(*) FROM sync_record_errors WHERE id = $1 AND status = 'RETRIED' AND resolved_by_admin_id IS NULL
		AND resolved_at IS NOT NULL`, first); n != 1 {
		t.Fatal("error lama harus RETRIED oleh sistem")
	}
	total := e.do("GET", logBase+"/sync-errors?database_id="+func() string { _, p := e.db(aCipta); return p.String() }(), tok, nil)
	e.expect(total, 200, "")
	if total.Body["meta"].(map[string]any)["total"].(float64) != 1 {
		t.Fatalf("jumlah error terbuka (badge) harus 1: %s", total.Raw)
	}

	// Coba ulang saat dokumen masih rusak: error ini RETRIED atas nama admin, error baru terbuka.
	second := e.one(`SELECT id FROM sync_record_errors WHERE accurate_database_id = $1 AND status = 'OPEN'`, ci)
	if err := e.s.RetryDocument(ctx, second, adminID); err != nil {
		t.Fatal(err)
	}
	if n := e.one(`SELECT count(*) FROM sync_record_errors WHERE id = $1 AND status = 'RETRIED' AND resolved_by_admin_id = $2`,
		second, adminID); n != 1 {
		t.Fatal("Coba ulang yang gagal lagi harus mencatat admin")
	}
	if count("OPEN") != 1 || count("RETRIED") != 2 {
		t.Fatalf("setelah coba ulang: OPEN %d, RETRIED %d", count("OPEN"), count("RETRIED"))
	}

	// I3-8: dokumen diperbaiki di Accurate → run berikutnya menutup error terbukanya tanpa admin.
	third := e.one(`SELECT id FROM sync_record_errors WHERE accurate_database_id = $1 AND status = 'OPEN'`, ci)
	e.fx.Mutate(func(x *fixture.Dataset) { x.Databases[0].DeliveryOrders[1].TransDate = "2026-11-23" })
	if err := e.s.Reconcile(ctx, ci, 30); err != nil {
		t.Fatal(err)
	}
	if n := e.one(`SELECT count(*) FROM sync_record_errors WHERE id = $1 AND status = 'RESOLVED' AND resolved_by_admin_id IS NULL
		AND resolved_at IS NOT NULL`, third); n != 1 || count("OPEN") != 0 {
		t.Fatalf("error harus RESOLVED oleh sistem; OPEN %d", count("OPEN"))
	}

	// Coba ulang yang berhasil: sistem menutup error di run itu, lalu admin peminta tetap dicatat. DO yang sudah
	// tersimpan hanya dibaca ulang lewat sinkron biasa, jadi last_update dimajukan melewati watermark.
	var orig time.Time
	e.fx.Mutate(func(x *fixture.Dataset) {
		d := &x.Databases[0].DeliveryOrders[1]
		orig, d.TransDate = d.LastUpdate, "2026-11-23x"
		for _, o := range x.Databases[0].DeliveryOrders {
			if o.LastUpdate.After(d.LastUpdate) {
				d.LastUpdate = o.LastUpdate
			}
		}
		d.LastUpdate = d.LastUpdate.Add(time.Minute)
	})
	t.Cleanup(func() { e.fx.Mutate(func(x *fixture.Dataset) { x.Databases[0].DeliveryOrders[1].LastUpdate = orig }) })
	if err := e.s.SyncEntity(ctx, ci, accurate.DeliveryOrder, "MANUAL", nil); err != nil {
		t.Fatal(err)
	}
	fourth := e.one(`SELECT id FROM sync_record_errors WHERE accurate_database_id = $1 AND status = 'OPEN'`, ci)
	e.fx.Mutate(func(x *fixture.Dataset) { x.Databases[0].DeliveryOrders[1].TransDate = "2026-11-23" })
	if err := e.s.RetryDocument(ctx, fourth, adminID); err != nil {
		t.Fatal(err)
	}
	if n := e.one(`SELECT count(*) FROM sync_record_errors WHERE id = $1 AND status = 'RESOLVED' AND resolved_by_admin_id = $2`,
		fourth, adminID); n != 1 {
		t.Fatal("Coba ulang yang berhasil harus RESOLVED atas nama admin")
	}
}
