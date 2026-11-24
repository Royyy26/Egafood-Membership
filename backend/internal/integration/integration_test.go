package integration

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"egafood-membership/backend/internal/integration/accurate"
	"egafood-membership/backend/internal/integration/accurate/fixture"
	"egafood-membership/backend/internal/platform/jobs"
)

const (
	aCipta   = "PT EGA MULTI CIPTA"
	aEgafood = "CV EGAFOOD"
	aBaru    = "PT CONTOH BARU"
	aTepung  = "PT TEPUNG JAGUNG NOMOR SATU"
)

var allPerms = []string{"accurate.account:view", "accurate.account:configure", "accurate.databases:view",
	"accurate.databases:configure", "accurate.databases:sync", "approvals:view"}

func TestConnectCallbackAndDiscovery(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_, tok := e.seedAdmin(allPerms, true)
	acc := e.connect(tok)

	// Token tersimpan terenkripsi, tidak sebagai teks biasa.
	if plain := e.one(`SELECT count(*) FROM accurate_accounts WHERE id = $1 AND
		(position('fixture-access'::bytea in access_token_enc) > 0 OR position('fixture-refresh'::bytea in refresh_token_enc) > 0)`,
		acc); plain != 0 {
		t.Fatal("token akses tersimpan tanpa enkripsi")
	}
	if n := e.one(`SELECT count(*) FROM river_job WHERE kind = 'accurate.discover' AND (args->>'account_id')::bigint = $1`, acc); n != 1 {
		t.Fatalf("job discover diantrekan %d kali", n)
	}
	if n := e.one(`SELECT count(*) FROM accurate_databases WHERE accurate_account_id = $1 AND discovery_status = 'DISCOVERED'
		AND integration_status = 'INACTIVE'`, acc); n != 6 {
		t.Fatalf("database ditemukan %d, harap 6", n)
	}

	// Discovery ulang: database yang hilang dari db-list → DISCOVERY_MISSING; yang lain tidak berubah.
	e.fx.Mutate(func(d *fixture.Dataset) { d.Databases[5].Hidden = true })
	res, err := e.s.discover(ctx, acc, nil)
	if err != nil || res.Discovered != 0 || res.Missing != 1 || res.Unchanged != 5 {
		t.Fatalf("discovery ulang: %+v %v", res, err)
	}
	r := e.do("GET", "/admin/integrations/accurate/databases?status=NOT_ACTIVE", tok, nil)
	e.expect(r, 200, "")
	for _, x := range r.list() {
		if int64(x.(map[string]any)["accurate_db_id"].(float64)) == e.dbID[aBaru] {
			t.Fatal("database yang hilang tidak boleh tampil sebagai Belum aktif")
		}
	}

	// State dirusak atau kedaluwarsa → redirect gagal, akun tidak berubah.
	cb := e.do("GET", "/admin/integrations/accurate/oauth/callback?code=x&state=rusak.abc", "", nil)
	if cb.Status != 302 || !strings.HasSuffix(cb.Header.Get("Location"), "akun=kedaluwarsa") {
		t.Fatalf("state rusak: %d %s", cb.Status, cb.Header.Get("Location"))
	}
	st, _ := e.s.signState(mustAdminPub(t, e, tok))
	e.s.SetClock(func() time.Time { return time.Now().Add(11 * time.Minute) })
	cb = e.do("GET", "/admin/integrations/accurate/oauth/callback?code=x&state="+st, "", nil)
	e.s.SetClock(time.Now)
	if !strings.HasSuffix(cb.Header.Get("Location"), "akun=kedaluwarsa") {
		t.Fatalf("state kedaluwarsa diterima: %s", cb.Header.Get("Location"))
	}

	// Status akun untuk kepala A-02.
	r = e.do("GET", "/admin/integrations/accurate/status", tok, nil)
	e.expect(r, 200, "")
	if len(r.list()) == 0 {
		t.Fatal("status akun kosong")
	}
}

func mustAdminPub(t *testing.T, e *env, tok string) uuid.UUID {
	t.Helper()
	r := e.do("GET", "/admin/me", tok, nil)
	e.expect(r, 200, "")
	id, _ := r.data()["id"].(string)
	u, err := uuid.Parse(id)
	if err != nil {
		t.Fatalf("/admin/me: %s", r.Raw)
	}
	return u
}

func TestActivationNeedsChecker(t *testing.T) {
	e := newEnv(t)
	_, maker := e.seedAdmin(allPerms, true)
	_, checker := e.seedAdmin(append([]string{"accurate.databases:approve"}, allPerms...), true)
	e.connect(maker)
	id, pub := e.db(aBaru)
	path := "/admin/integrations/accurate/databases/" + pub.String()

	body := map[string]any{"sync_interval_minutes": 15, "backfill_from_date": "2026-11-01", "note": "mulai sinkron"}
	e.expect(e.do("POST", path+"/activate", maker, map[string]any{"sync_interval_minutes": 0, "backfill_from_date": "2099-01-01"},
		"Idempotency-Key", uniq("idem-key-")), 422, "VALIDATION_FAILED")
	// IL-8: minimum dari sync.min_interval_minutes (15 di data uji) juga berlaku saat aktivasi.
	below := e.do("POST", path+"/activate", maker, map[string]any{"sync_interval_minutes": 14, "backfill_from_date": "2026-11-01"},
		"Idempotency-Key", uniq("idem-key-"))
	e.expect(below, 422, "VALIDATION_FAILED")
	if !strings.Contains(string(below.Raw), "BELOW_MINIMUM") {
		t.Fatalf("aktivasi di bawah minimum: %s", below.Raw)
	}
	key := uniq("idem-key-")
	r := e.do("POST", path+"/activate", maker, body, "Idempotency-Key", key)
	e.expect(r, 202, "")
	apID := r.data()["id"].(string)
	if r.data()["status"] != "PENDING" {
		t.Fatalf("pengajuan: %s", r.Raw)
	}
	// Kunci yang sama + isi sama → pengajuan yang sama; pengajuan kedua dengan kunci lain → sudah ada yang aktif.
	e.expect(e.do("POST", path+"/activate", maker, body, "Idempotency-Key", key), 202, "")
	e.expect(e.do("POST", path+"/activate", maker, body, "Idempotency-Key", uniq("idem-key-")), 409, "APPROVAL_ALREADY_PENDING")

	d := e.do("GET", path, maker, nil)
	e.expect(d, 200, "")
	if d.data()["pending_approval"] == nil || d.data()["display_status"] != "NOT_ACTIVE" {
		t.Fatalf("detail sebelum disetujui: %s", d.Raw)
	}
	// Maker tidak bisa menyetujui sendiri.
	e.expect(e.do("POST", "/admin/approvals/"+apID+"/approve", maker, map[string]any{}), 403, "")
	e.expect(e.do("POST", "/admin/approvals/"+apID+"/approve", checker, map[string]any{"note": "ok"}), 200, "")

	d = e.do("GET", path, maker, nil)
	if d.data()["integration_status"] != "ACTIVE" || d.data()["display_status"] != "POINTS_PAUSED" ||
		d.data()["point_processing_pause_reason"] != "NOT_ACTIVATED" || d.data()["pending_approval"] != nil {
		t.Fatalf("detail setelah disetujui: %s", d.Raw)
	}
	if n := e.one(`SELECT count(*) FROM river_job WHERE kind = 'accurate.sync' AND (args->>'database_id')::bigint = $1`, id); n != 5 {
		t.Fatalf("job sinkron %d, harap 5", n)
	}
	if n := e.one(`SELECT count(*) FROM river_job WHERE kind = 'accurate.resync_range' AND args->>'trigger' = 'BACKFILL'
		AND (args->>'database_id')::bigint = $1 AND args->>'from' = '2026-11-01'`, id); n != 1 {
		t.Fatalf("job backfill %d, harap 1", n)
	}
	// Aktif → aktivasi lagi ditolak; nonaktifkan lewat pengajuan.
	e.expect(e.do("POST", path+"/activate", maker, body, "Idempotency-Key", uniq("idem-key-")), 409, "STATE_CONFLICT")
	e.expect(e.do("POST", path+"/deactivate", maker, map[string]any{"reason": "x"}, "Idempotency-Key", uniq("idem-key-")), 422, "")
	r = e.do("POST", path+"/deactivate", maker, map[string]any{"reason": "kontrak berakhir"}, "Idempotency-Key", uniq("idem-key-"))
	e.expect(r, 202, "")
	e.expect(e.do("POST", "/admin/approvals/"+r.data()["id"].(string)+"/approve", checker, map[string]any{}), 200, "")
	d = e.do("GET", path, maker, nil)
	if d.data()["display_status"] != "DEACTIVATED" || d.data()["point_processing_pause_reason"] != "DEACTIVATED" {
		t.Fatalf("setelah nonaktif: %s", d.Raw)
	}
}

func TestSyncAllEntities(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_, tok := e.seedAdmin(allPerms, true)
	e.connect(tok)
	id := e.activate(aCipta)
	syncAll := func() {
		t.Helper()
		for _, ent := range accurate.Entities {
			if err := e.s.SyncEntity(ctx, id, ent, "MANUAL", nil); err != nil {
				t.Fatalf("sinkron %s: %v", ent, err)
			}
		}
	}
	syncAll()
	if n := e.one(`SELECT count(*) FROM accurate_customers WHERE accurate_database_id = $1`, id); n != 5 {
		t.Fatalf("customer %d", n)
	}
	if n := e.one(`SELECT count(*) FROM accurate_customers WHERE accurate_database_id = $1 AND mobile_phone_e164 = '+6281234567801'`, id); n != 1 {
		t.Fatal("nomor HP tidak dinormalkan ke E.164")
	}
	if n := e.one(`SELECT count(*) FROM accurate_items WHERE accurate_database_id = $1`, id); n != 3 {
		t.Fatalf("item %d", n)
	}
	if n := e.one(`SELECT count(*) FROM delivery_orders WHERE accurate_database_id = $1 AND current_revision_no = 1
		AND last_evaluated_at IS NULL`, id); n != 5 {
		t.Fatalf("DO %d, harap 5", n)
	}
	// DO tanpa harga tetap tersimpan (mesin poin I-3 yang menandai NEEDS_REVIEW).
	if n := e.one(`SELECT count(*) FROM delivery_orders d JOIN delivery_order_revisions r ON r.delivery_order_id = d.id
		JOIN delivery_order_lines l ON l.revision_id = r.id WHERE d.accurate_database_id = $1 AND d.do_number = 'DO-2026-00244'
		AND l.unit_price IS NULL`, id); n != 1 {
		t.Fatal("DO tanpa harga tidak tersimpan apa adanya")
	}
	// Faktur: baris dengan nomor DO dikenal → terhubung; nomor tidak ada → kosong.
	if n := e.one(`SELECT count(*) FROM sales_invoice_lines l JOIN sales_invoices i ON i.id = l.sales_invoice_id
		WHERE i.accurate_database_id = $1 AND l.delivery_order_id IS NOT NULL`, id); n != 3 {
		t.Fatalf("baris faktur terhubung DO %d, harap 3", n)
	}
	if n := e.one(`SELECT count(*) FROM sales_invoice_lines l JOIN sales_invoices i ON i.id = l.sales_invoice_id
		WHERE i.accurate_database_id = $1 AND l.delivery_order_number = 'DO-TIDAK-ADA' AND l.delivery_order_id IS NULL`, id); n != 1 {
		t.Fatal("nomor DO tidak dikenal harus dibiarkan tanpa DO")
	}
	if n := e.one(`SELECT count(*) FROM sales_returns WHERE accurate_database_id = $1 AND review_status = 'PENDING_REVIEW'
		AND delivery_order_id IS NULL`, id); n != 1 {
		t.Fatal("retur tanpa referensi harus PENDING_REVIEW")
	}
	if n := e.one(`SELECT count(*) FROM sales_returns WHERE accurate_database_id = $1 AND review_status = 'NOT_REQUIRED'
		AND delivery_order_id IS NOT NULL`, id); n != 1 {
		t.Fatal("retur dengan nomor DO harus terhubung")
	}
	// Nomor DO dicocokkan per database: DO bernomor sama di database lain tidak dipakai (EC-R9).
	if n := e.one(`SELECT count(*) FROM sales_invoice_lines l JOIN sales_invoices i ON i.id = l.sales_invoice_id
		JOIN delivery_orders d ON d.id = l.delivery_order_id WHERE i.accurate_database_id = $1 AND d.accurate_database_id <> $1`, id); n != 0 {
		t.Fatal("resolusi nomor DO lintas database")
	}
	rev := e.one(`SELECT count(*) FROM delivery_order_revisions r JOIN delivery_orders d ON d.id = r.delivery_order_id
		WHERE d.accurate_database_id = $1`, id)
	raw := e.one(`SELECT count(*) FROM accurate_raw_documents WHERE accurate_database_id = $1`, id)

	// Sinkron ulang tanpa perubahan: hash sama → tidak ada revisi atau payload baru (L2).
	syncAll()
	if n := e.one(`SELECT count(*) FROM delivery_order_revisions r JOIN delivery_orders d ON d.id = r.delivery_order_id
		WHERE d.accurate_database_id = $1`, id); n != rev {
		t.Fatalf("revisi bertambah tanpa perubahan: %d → %d", rev, n)
	}
	if n := e.one(`SELECT count(*) FROM accurate_raw_documents WHERE accurate_database_id = $1`, id); n != raw {
		t.Fatal("payload mentah tersimpan ganda")
	}
	if n := e.one(`SELECT unchanged_count FROM sync_runs WHERE accurate_database_id = $1 AND entity = 'CUSTOMER'
		ORDER BY id DESC LIMIT 1`, id); n != 5 {
		t.Fatalf("run kedua customer unchanged %d", n)
	}

	// Perubahan status saja → revisi STATUS; perubahan baris → UPDATED.
	later := time.Date(2026, 11, 23, 9, 0, 0, 0, time.UTC)
	e.fx.Mutate(func(d *fixture.Dataset) {
		x := &d.Databases[0].DeliveryOrders[2]
		x.Status, x.LastUpdate = "Terproses", later
		y := &d.Databases[0].DeliveryOrders[3]
		y.Lines[0].Quantity, y.LastUpdate = "12", later
	})
	if err := e.s.SyncEntity(ctx, id, accurate.DeliveryOrder, "MANUAL", nil); err != nil {
		t.Fatal(err)
	}
	for num, want := range map[string]string{"DO-2026-01233": "STATUS", "DO-2026-01234": "UPDATED"} {
		var ct string
		if err := e.pool.QueryRow(ctx, `SELECT r.change_type FROM delivery_order_revisions r JOIN delivery_orders d
			ON d.id = r.delivery_order_id WHERE d.accurate_database_id = $1 AND d.do_number = $2 AND r.revision_no = 2`,
			id, num).Scan(&ct); err != nil || ct != want {
			t.Fatalf("%s revisi 2 = %q, harap %s (%v)", num, ct, want, err)
		}
	}
	// Watermark = lastUpdate terbesar yang terproses.
	var wm time.Time
	if err := e.pool.QueryRow(ctx, `SELECT watermark_last_update FROM sync_cursors WHERE accurate_database_id = $1
		AND entity = 'DELIVERY_ORDER'`, id).Scan(&wm); err != nil || !wm.Equal(later) {
		t.Fatalf("watermark %v (%v)", wm, err)
	}

	// Detail A-02: cursor lima entitas, run terakhir ber-ID buram.
	_, pub := e.db(aCipta)
	d := e.do("GET", "/admin/integrations/accurate/databases/"+pub.String(), tok, nil)
	e.expect(d, 200, "")
	if len(d.data()["cursors"].([]any)) != 5 || len(d.data()["recent_runs"].([]any)) == 0 || d.data()["last_error"] != nil {
		t.Fatalf("detail: %s", d.Raw)
	}
	if d.data()["last_success_sync_at"] == nil || d.data()["display_status"] != "POINTS_PAUSED" {
		t.Fatalf("status setelah sinkron: %s", d.Raw)
	}
}

func TestLateDOResolvesInvoiceAndReturn(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_, tok := e.seedAdmin(allPerms, true)
	e.connect(tok)
	id := e.activate(aTepung)
	// Faktur dan retur lebih dulu, DO menyusul (urutan entitas tidak saling menunggu).
	for _, ent := range []accurate.Entity{accurate.SalesInvoice, accurate.SalesReturn, accurate.DeliveryOrder} {
		if err := e.s.SyncEntity(ctx, id, ent, "MANUAL", nil); err != nil {
			t.Fatal(err)
		}
	}
	if n := e.one(`SELECT count(*) FROM sales_invoice_lines l JOIN sales_invoices i ON i.id = l.sales_invoice_id
		WHERE i.accurate_database_id = $1 AND l.delivery_order_id IS NOT NULL`, id); n != 3 {
		t.Fatalf("baris faktur terhubung setelah DO datang: %d", n)
	}
	if n := e.one(`SELECT count(*) FROM sales_returns WHERE accurate_database_id = $1 AND delivery_order_id IS NOT NULL
		AND review_status = 'NOT_REQUIRED'`, id); n != 1 {
		t.Fatal("retur tidak terhubung setelah DO datang")
	}
}

func TestErrorClasses(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_, tok := e.seedAdmin(allPerms, true)
	acc := e.connect(tok)

	// Sesi gagal dibuka → SESSION_ERROR, run FAILED, Bermasalah dengan saran muat ulang sesi.
	eg := e.activate(aEgafood)
	err := e.s.SyncEntity(ctx, eg, accurate.DeliveryOrder, "SCHEDULED", nil)
	if !errors.Is(err, accurate.ErrSession) {
		t.Fatalf("harap ErrSession, dapat %v", err)
	}
	if res := result(err, 1); res == nil || errors.As(res, new(*river.JobCancelError)) {
		t.Fatalf("error sesi harus di-retry: %v", res)
	}
	_, pub := e.db(aEgafood)
	d := e.do("GET", "/admin/integrations/accurate/databases/"+pub.String(), tok, nil)
	le, _ := d.data()["last_error"].(map[string]any)
	if d.data()["display_status"] != "PROBLEM" || d.data()["failing_since"] == nil || le["suggested_action"] != "RELOAD_SESSION" {
		t.Fatalf("detail sesi gagal: %s", d.Raw)
	}
	// Muat ulang sesi setelah Accurate pulih → CONNECTED.
	e.fx.Mutate(func(x *fixture.Dataset) { x.Databases[3].Session = "OK" })
	r := e.do("POST", "/admin/integrations/accurate/databases/"+pub.String()+"/session/reload", tok, nil)
	e.expect(r, 200, "")
	if r.data()["connection_status"] != "CONNECTED" {
		t.Fatalf("muat ulang sesi: %s", r.Raw)
	}

	// Gangguan sementara → error yang di-retry; batas laju → snooze, run CANCELLED (bukan gagal).
	ci := e.activate(aCipta)
	e.fx.Mutate(func(x *fixture.Dataset) { x.Databases[0].TemporaryFailures = 2 })
	err = e.s.SyncEntity(ctx, ci, accurate.Customer, "SCHEDULED", nil)
	if !errors.Is(err, accurate.ErrTemporary) {
		t.Fatalf("harap ErrTemporary, dapat %v", err)
	}
	e.fx.Mutate(func(x *fixture.Dataset) { x.Databases[0].TemporaryFailures = 0; x.Databases[0].RateLimited = 1 })
	err = e.s.SyncEntity(ctx, ci, accurate.Customer, "SCHEDULED", nil)
	if !errors.Is(err, accurate.ErrRateLimited) || !errors.As(result(err, 1), new(*river.JobSnoozeError)) {
		t.Fatalf("batas laju harus snooze: %v", err)
	}
	var st string
	_ = e.pool.QueryRow(ctx, `SELECT status FROM sync_runs WHERE accurate_database_id = $1 ORDER BY id DESC LIMIT 1`, ci).Scan(&st)
	if st != "CANCELLED" {
		t.Fatalf("run batas laju %s", st)
	}

	// Data rusak satu dokumen → sync_record_errors, run PARTIAL, dokumen lain tetap masuk.
	e.fx.Mutate(func(x *fixture.Dataset) { x.Databases[0].DeliveryOrders[1].TransDate = "23-11-2026" })
	if err := e.s.SyncEntity(ctx, ci, accurate.DeliveryOrder, "MANUAL", nil); err != nil {
		t.Fatal(err)
	}
	if n := e.one(`SELECT count(*) FROM sync_runs WHERE accurate_database_id = $1 AND entity = 'DELIVERY_ORDER' AND status = 'PARTIAL'
		AND failed_count = 1`, ci); n != 1 {
		t.Fatal("run harus PARTIAL dengan satu dokumen gagal")
	}
	if n := e.one(`SELECT count(*) FROM sync_record_errors WHERE accurate_database_id = $1 AND error_code = 'INVALID_DATE'`, ci); n != 1 {
		t.Fatal("error dokumen tidak tercatat")
	}
	if n := e.one(`SELECT count(*) FROM delivery_orders WHERE accurate_database_id = $1`, ci); n != 4 {
		t.Fatalf("DO lain harus tetap masuk: %d", n)
	}

	// Token ditolak → diperbarui sekali; tetap ditolak → akun AUTH_ERROR, job dihentikan, sinkron manual 409.
	e.fx.Mutate(func(x *fixture.Dataset) { x.Account.AuthError = true })
	err = e.s.SyncEntity(ctx, ci, accurate.Item, "SCHEDULED", nil)
	if !errors.Is(err, accurate.ErrAuth) || !errors.As(result(err, 1), new(*river.JobCancelError)) {
		t.Fatalf("auth harus dibatalkan tanpa retry: %v", err)
	}
	if n := e.one(`SELECT count(*) FROM accurate_accounts WHERE id = $1 AND connection_status = 'AUTH_ERROR'`, acc); n != 1 {
		t.Fatal("akun harus AUTH_ERROR")
	}
	if n := e.one(`SELECT count(*) FROM audit_logs l JOIN accurate_accounts a ON l.entity_id = a.public_id::text
		WHERE a.id = $1 AND l.action = 'accurate_account.error'`, acc); n != 1 {
		t.Fatalf("audit error akun harus satu baris dengan public_id, dapat %d", n)
	}
	_, cpub := e.db(aCipta)
	e.expect(e.do("POST", "/admin/integrations/accurate/databases/"+cpub.String()+"/sync", tok, nil), 409, "ACCURATE_DISCONNECTED")
	sa := e.do("POST", "/admin/integrations/accurate/databases/sync-all", tok, nil)
	e.expect(sa, 202, "")
	if s, _ := sa.data()["skipped"].([]any); len(s) == 0 {
		t.Fatalf("sync-all harus melewati database akun terputus: %s", sa.Raw)
	}
	d = e.do("GET", "/admin/integrations/accurate/databases/"+cpub.String(), tok, nil)
	le, _ = d.data()["last_error"].(map[string]any)
	if le["suggested_action"] != "RECONNECT_ACCOUNT" {
		t.Fatalf("saran akun terputus: %s", d.Raw)
	}
}

// Pengaturan wajib kosong → run FAILED dengan SETTING_REQUIRED (terlihat di A-02), job dibatalkan, bukan di-retry.
func TestSettingRequiredIsVisible(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_, tok := e.seedAdmin(allPerms, true)
	e.connect(tok)
	id := e.activate(aBaru)
	const key = "sync.last_update_overlap_minutes"
	var saved string
	if err := e.pool.QueryRow(ctx, `DELETE FROM system_settings WHERE key = $1 RETURNING value::text`, key).Scan(&saved); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = e.pool.Exec(context.Background(), `INSERT INTO system_settings (key, value) VALUES ($1, $2::jsonb)
			ON CONFLICT (key) DO NOTHING`, key, saved)
	})
	err := e.s.SyncEntity(ctx, id, accurate.Customer, "SCHEDULED", nil)
	if !errors.As(result(err, 1), new(*river.JobCancelError)) {
		t.Fatalf("pengaturan kosong harus membatalkan job: %v", err)
	}
	if n := e.one(`SELECT count(*) FROM sync_runs WHERE accurate_database_id = $1 AND status = 'FAILED'
		AND error_code = 'SETTING_REQUIRED'`, id); n != 1 {
		t.Fatalf("run SETTING_REQUIRED: %d", n)
	}
	_, pub := e.db(aBaru)
	d := e.do("GET", "/admin/integrations/accurate/databases/"+pub.String(), tok, nil)
	le, _ := d.data()["last_error"].(map[string]any)
	if d.data()["failing_since"] == nil || le["code"] != "SETTING_REQUIRED" || le["suggested_action"] != "CONFIGURE_SETTINGS" {
		t.Fatalf("detail pengaturan kosong: %s", d.Raw)
	}
}

func TestReconcileAndRange(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_, tok := e.seedAdmin(allPerms, true)
	e.connect(tok)
	id := e.activate(aCipta)
	e.s.SetClock(func() time.Time { return time.Date(2026, 11, 24, 10, 0, 0, 0, time.UTC) })
	defer e.s.SetClock(time.Now)

	// Backfill rentang: DO diambil berdasarkan transDate, watermark tidak berubah.
	if err := e.s.SyncRange(ctx, id, time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 11, 19, 0, 0, 0, 0, time.UTC), "BACKFILL", nil); err != nil {
		t.Fatal(err)
	}
	if n := e.one(`SELECT count(*) FROM delivery_orders WHERE accurate_database_id = $1`, id); n != 2 {
		t.Fatalf("backfill DO %d, harap 2", n)
	}
	if n := e.one(`SELECT count(*) FROM sync_cursors WHERE accurate_database_id = $1`, id); n != 0 {
		t.Fatal("backfill tidak boleh mengubah watermark")
	}
	// Rekonsiliasi: DO di Accurate yang belum ada diambil; DO yang dihapus di Accurate ditandai terhapus.
	if err := e.s.Reconcile(ctx, id, 30); err != nil {
		t.Fatal(err)
	}
	if n := e.one(`SELECT count(*) FROM delivery_orders WHERE accurate_database_id = $1`, id); n != 5 {
		t.Fatalf("rekonsiliasi harus mengambil DO yang terlewat: %d", n)
	}
	var doID int64
	e.fx.Mutate(func(x *fixture.Dataset) {
		doID = x.Databases[0].DeliveryOrders[0].ID
		x.Databases[0].DeletedDeliveryOrders = []int64{doID}
	})
	if err := e.s.Reconcile(ctx, id, 30); err != nil {
		t.Fatal(err)
	}
	if n := e.one(`SELECT count(*) FROM delivery_orders d JOIN delivery_order_revisions r ON r.delivery_order_id = d.id
		WHERE d.accurate_database_id = $1 AND d.accurate_do_id = $2 AND d.deleted_in_source AND r.change_type = 'DELETED'
		AND r.raw_document_id IS NULL AND d.last_evaluated_at IS NULL`, id, doID); n != 1 {
		t.Fatal("DO terhapus harus punya revisi DELETED")
	}
	// Rekonsiliasi ulang tidak menambah revisi DELETED kedua.
	if err := e.s.Reconcile(ctx, id, 30); err != nil {
		t.Fatal(err)
	}
	if n := e.one(`SELECT count(*) FROM delivery_order_revisions r JOIN delivery_orders d ON d.id = r.delivery_order_id
		WHERE d.accurate_do_id = $1 AND d.accurate_database_id = $2 AND r.change_type = 'DELETED'`, doID, id); n != 1 {
		t.Fatalf("revisi DELETED %d", n)
	}
}

func TestDataScopeAndPermissions(t *testing.T) {
	e := newEnv(t)
	_, owner := e.seedAdmin(allPerms, true)
	e.connect(owner)
	ci, _ := e.db(aCipta)
	_, tpub := e.db(aTepung)
	_, scoped := e.seedAdmin([]string{"accurate.databases:view", "accurate.databases:sync"}, false, ci)

	r := e.do("GET", "/admin/integrations/accurate/databases", scoped, nil)
	e.expect(r, 200, "")
	if len(r.list()) != 1 {
		t.Fatalf("admin berscope melihat %d database", len(r.list()))
	}
	e.expect(e.do("GET", "/admin/integrations/accurate/databases/"+tpub.String(), scoped, nil), 404, "NOT_FOUND")
	e.expect(e.do("POST", "/admin/integrations/accurate/databases/"+tpub.String()+"/sync", scoped, nil), 404, "NOT_FOUND")
	e.expect(e.do("POST", "/admin/integrations/accurate/connect", scoped, nil), 403, "FORBIDDEN")
	e.expect(e.do("POST", "/admin/integrations/accurate/databases/refresh", scoped, nil), 403, "FORBIDDEN")
	e.expect(e.do("GET", "/admin/integrations/accurate/databases?status=APA", scoped, nil), 422, "VALIDATION_FAILED")
}

func TestManualSyncAndDispatch(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_, tok := e.seedAdmin(allPerms, true)
	e.connect(tok)
	id := e.activate(aCipta)
	_, pub := e.db(aCipta)
	path := "/admin/integrations/accurate/databases/" + pub.String() + "/sync"

	e.expect(e.do("POST", path+"?entity=APA", tok, nil), 422, "VALIDATION_FAILED")
	r := e.do("POST", path+"?entity=DELIVERY_ORDER", tok, nil)
	e.expect(r, 202, "")
	if q := r.data()["queued_entities"].([]any); len(q) != 1 || q[0] != "DELIVERY_ORDER" {
		t.Fatalf("antrean: %s", r.Raw)
	}
	// Job yang sama masih antre → tidak diantrekan dua kali (kunci unik database + entitas).
	r = e.do("POST", path, tok, nil)
	e.expect(r, 202, "")
	if q := r.data()["queued_entities"].([]any); len(q) != 4 {
		t.Fatalf("antrean kedua: %s", r.Raw)
	}
	// Belum aktif → 409.
	_, bpub := e.db(aBaru)
	e.expect(e.do("POST", "/admin/integrations/accurate/databases/"+bpub.String()+"/sync", tok, nil), 409, "STATE_CONFLICT")

	// Dispatch: semua entitas database aktif yang belum pernah berjalan terjadwal ikut diantrekan, sekali saja.
	if _, err := e.s.Dispatch(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := e.s.Dispatch(ctx); err != nil {
		t.Fatal(err)
	}
	if n := e.one(`SELECT count(*) FROM river_job WHERE kind = 'accurate.sync' AND (args->>'database_id')::bigint = $1
		AND state = 'available'`, id); n != 5 {
		t.Fatalf("job sinkron antre %d, harap 5", n)
	}
}

// TestWorkerEndToEnd menjalankan River sungguhan: aktivasi → worker mengerjakan sinkron dan backfill.
func TestWorkerEndToEnd(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_, maker := e.seedAdmin(allPerms, true)
	_, checker := e.seedAdmin(append([]string{"accurate.databases:approve"}, allPerms...), true)
	e.connect(maker)
	id, pub := e.db(aCipta)
	r := e.do("POST", "/admin/integrations/accurate/databases/"+pub.String()+"/activate", maker,
		map[string]any{"sync_interval_minutes": 15, "backfill_from_date": "2026-11-01"}, "Idempotency-Key", uniq("idem-key-"))
	e.expect(r, 202, "")
	e.expect(e.do("POST", "/admin/approvals/"+r.data()["id"].(string)+"/approve", checker, map[string]any{}), 200, "")

	workers := river.NewWorkers()
	if err := e.s.Workers(workers); err != nil {
		t.Fatal(err)
	}
	jc, err := jobs.NewWorker(e.pool, workers, jobs.WorkerConfig{MaxWorkers: 4})
	if err != nil {
		t.Fatal(err)
	}
	e.s.SetJobs(jc)
	if err := jc.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() {
		stop, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		_ = jc.Stop(stop)
	}()
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		if e.one(`SELECT count(*) FROM river_job WHERE (args->>'database_id')::bigint = $1
			AND kind IN ('accurate.sync', 'accurate.resync_range') AND state NOT IN ('completed', 'cancelled', 'discarded')`, id) == 0 {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	// Backfill wajib selesai. Sinkron DO terjadwal boleh dilewati bila backfill sedang memegang kunci DO
	// (jadwal berikutnya mengambilnya); entitas lain wajib berjalan.
	if n := e.one(`SELECT count(*) FROM sync_runs WHERE accurate_database_id = $1 AND trigger_type = 'BACKFILL'
		AND status = 'SUCCEEDED'`, id); n != 1 {
		t.Fatalf("backfill selesai %d, harap 1", n)
	}
	if n := e.one(`SELECT count(DISTINCT entity) FROM sync_runs WHERE accurate_database_id = $1 AND trigger_type = 'SCHEDULED'
		AND status IN ('SUCCEEDED', 'PARTIAL') AND entity <> 'DELIVERY_ORDER'`, id); n != 4 {
		t.Fatalf("entitas terjadwal selesai %d, harap 4", n)
	}
	if n := e.one(`SELECT count(*) FROM delivery_orders WHERE accurate_database_id = $1`, id); n != 5 {
		t.Fatalf("DO setelah worker %d", n)
	}
}
