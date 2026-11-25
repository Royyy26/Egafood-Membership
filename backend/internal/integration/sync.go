package integration

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/integration/accurate"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/phone"
)

// Siklus sinkron satu (database, entitas): dokumen 20 §5.2. Satu dokumen = satu transaksi; watermark dan
// penutupan sync_runs = satu transaksi setelah semua halaman selesai.

const entityReconcile = "RECONCILE_DELIVERY_ORDER"

// errSkip: job tidak perlu berjalan (database tidak aktif).
var errSkip = errors.New("sinkron dilewati")

// errBusy: entitas yang sama sedang dikerjakan proses lain. Sinkron terjadwal/manual dilewati (jadwal berikutnya
// mengambil perubahannya); backfill, sinkron ulang rentang, dan rekonsiliasi ditunda lalu dicoba lagi.
var errBusy = errors.New("entitas sedang disinkron")

// dataError: kesalahan satu dokumen (kelas Data, dokumen 20 §5.7). Dicatat di sync_record_errors; dokumen
// lain tetap diproses.
type dataError struct{ code, msg string }

func (e *dataError) Error() string { return e.code + ": " + e.msg }

func dataErr(code, format string, a ...any) error { return &dataError{code, fmt.Sprintf(format, a...)} }

type counts struct{ fetched, created, updated, unchanged, failed int }

type outcome int

const (
	created outcome = iota
	updated
	unchanged
)

func (c *counts) add(o outcome) {
	switch o {
	case created:
		c.created++
	case updated:
		c.updated++
	default:
		c.unchanged++
	}
}

type run struct {
	id      int64
	db      *database
	entity  string
	counts  counts
	maxSeen *time.Time
}

func (r *run) seen(t time.Time) {
	if !t.IsZero() && (r.maxSeen == nil || t.After(*r.maxSeen)) {
		r.maxSeen = &t
	}
}

// lockEntity: satu proses per (database, entitas) walau job berbeda jenis (terjadwal, manual, backfill).
// Kunci advisory sesi dilepas saat fungsi unlock dipanggil.
func (s *Service) lockEntity(ctx context.Context, dbID int64, entity string) (func(), error) {
	c, err := s.pool.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	var ok bool
	if err := c.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtext('accurate-sync'), hashtext($1))`,
		fmt.Sprintf("%d:%s", dbID, entity)).Scan(&ok); err != nil {
		c.Release()
		return nil, err
	}
	if !ok {
		c.Release()
		return nil, errBusy
	}
	return func() {
		_, _ = c.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock(hashtext('accurate-sync'), hashtext($1))`,
			fmt.Sprintf("%d:%s", dbID, entity))
		c.Release()
	}, nil
}

func (s *Service) openRun(ctx context.Context, d *database, entity, trigger string, adminID *int64, from, to *time.Time) (*run, error) {
	r := &run{db: d, entity: entity}
	err := s.pool.QueryRow(ctx, `INSERT INTO sync_runs (accurate_database_id, entity, trigger_type, triggered_by_admin_id,
		range_from, range_to, started_at) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		d.ID, entity, trigger, adminID, from, to, s.now()).Scan(&r.id)
	return r, err
}

// closeRun menutup sync_runs. cursor != "" → watermark ikut maju dalam transaksi yang sama.
func (s *Service) closeRun(ctx context.Context, r *run, cursor string, runErr error) error {
	ctx = context.WithoutCancel(ctx)
	status, code, summary := "SUCCEEDED", "", ""
	switch {
	case runErr == nil && r.counts.failed > 0:
		status = "PARTIAL"
	case errors.Is(runErr, accurate.ErrRateLimited):
		status, code = "CANCELLED", "RATE_LIMITED"
	case runErr != nil:
		status, code = "FAILED", errorCode(runErr)
		summary = "Sinkron gagal: " + code
	}
	return db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		now := s.now()
		if _, err := tx.Exec(ctx, `UPDATE sync_runs SET status = $2, finished_at = $3, fetched_count = $4, created_count = $5,
			updated_count = $6, unchanged_count = $7, failed_count = $8, error_code = NULLIF($9, ''),
			error_summary = NULLIF($10, '') WHERE id = $1`, r.id, status, now, r.counts.fetched, r.counts.created,
			r.counts.updated, r.counts.unchanged, r.counts.failed, code, summary); err != nil {
			return err
		}
		switch status {
		case "SUCCEEDED", "PARTIAL":
			if cursor != "" {
				if _, err := tx.Exec(ctx, `
					INSERT INTO sync_cursors (accurate_database_id, entity, watermark_last_update, last_run_id, updated_at)
					VALUES ($1, $2, $3, $4, $5)
					ON CONFLICT (accurate_database_id, entity) DO UPDATE SET
					  watermark_last_update = GREATEST(sync_cursors.watermark_last_update, EXCLUDED.watermark_last_update),
					  last_run_id = EXCLUDED.last_run_id, updated_at = EXCLUDED.updated_at`,
					r.db.ID, cursor, r.maxSeen, r.id, now); err != nil {
					return err
				}
			}
			_, err := tx.Exec(ctx, `UPDATE accurate_databases SET last_success_sync_at = $2 WHERE id = $1`, r.db.ID, now)
			return err
		case "FAILED":
			_, err := tx.Exec(ctx, `UPDATE accurate_databases SET last_failed_sync_at = $2 WHERE id = $1`, r.db.ID, now)
			return err
		}
		return nil
	})
}

func errorCode(err error) string {
	switch {
	case errors.Is(err, errAccountDisconnected):
		return "ACCOUNT_DISCONNECTED"
	case strings.Contains(err.Error(), "SETTING_REQUIRED"):
		return "SETTING_REQUIRED"
	}
	return accurate.Code(err)
}

// recordError mencatat kesalahan satu dokumen tanpa menghentikan run. Entitas yang dicatat adalah jenis dokumen
// (bukan jenis run), agar error dari rekonsiliasi bisa dicoba ulang sebagai DO. Payload mentah disimpan bila
// berupa JSON (RAL-5 a, dokumen 23), di transaksi sendiri karena transaksi dokumen sudah dibatalkan.
func (s *Service) recordError(ctx context.Context, r *run, e accurate.Entity, accurateID int64, raw json.RawMessage, err error) error {
	ctx = context.WithoutCancel(ctx)
	r.counts.failed++
	code, msg := "INTERNAL_ERROR", err.Error()
	var de *dataError
	if errors.As(err, &de) {
		code, msg = de.code, de.msg
	}
	return db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var rawID *int64
		if len(raw) > 0 {
			sp, err := tx.Begin(ctx)
			if err != nil {
				return err
			}
			id, _, serr := s.storeRaw(ctx, sp, r.db.ID, e, accurateID, raw)
			if serr == nil {
				rawID = &id
				if err := sp.Commit(ctx); err != nil {
					return err
				}
			} else {
				_ = sp.Rollback(ctx) // payload bukan JSON: error tetap dicatat tanpa payload
			}
		}
		if err := s.supersedeOpen(ctx, tx, r.db.ID, e, accurateID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO sync_record_errors (sync_run_id, accurate_database_id, entity, accurate_id,
			error_code, message, raw_document_id) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			r.id, r.db.ID, string(e), accurateID, code, msg, rawID)
		return err
	})
}

// supersedeOpen menjaga satu error terbuka per dokumen (A-28.3, dokumen 23; indeks sync_record_errors_one_open_idx).
// Sebelum error baru dicatat, error terbuka lama untuk dokumen yang sama ditandai RETRIED oleh sistem, sama seperti
// Coba ulang yang gagal lagi (dokumen 23 butir 14). Riwayatnya tetap bisa dilihat lewat filter status.
func (s *Service) supersedeOpen(ctx context.Context, tx pgx.Tx, dbID int64, e accurate.Entity, accurateID int64) error {
	_, err := tx.Exec(ctx, `UPDATE sync_record_errors SET status = 'RETRIED', resolved_at = $4
		WHERE accurate_database_id = $1 AND entity = $2 AND accurate_id = $3 AND status = 'OPEN'`,
		dbID, string(e), accurateID, s.now())
	return err
}

// resolveOpen: error terbuka dokumen yang kini berhasil disimpan → RESOLVED tanpa admin (I3-8). Bila penyimpanan
// itu berasal dari Coba ulang, RetryDocument kemudian mencatat admin yang memintanya.
func (s *Service) resolveOpen(ctx context.Context, tx pgx.Tx, dbID int64, e accurate.Entity, accurateID int64) error {
	_, err := tx.Exec(ctx, `UPDATE sync_record_errors SET status = 'RESOLVED', resolved_at = $4
		WHERE accurate_database_id = $1 AND entity = $2 AND accurate_id = $3 AND status = 'OPEN'`,
		dbID, string(e), accurateID, s.now())
	return err
}

// call menjalankan panggilan adapter dengan pemulihan dokumen 20 §5.7: token diperbarui sekali saat ErrAuth,
// sesi dibuka ulang sekali saat ErrSession.
func (s *Service) call(ctx context.Context, d *database, c *accurate.Conn, fn func(accurate.Conn) error) error {
	err := fn(*c)
	switch {
	case errors.Is(err, accurate.ErrAuth):
		if rerr := s.refreshToken(ctx, d.AccountID); rerr != nil {
			s.markAccountError(ctx, d.AccountID, err)
			return err
		}
		acc, lerr := s.loadAccount(ctx, s.pool, d.AccountID, false)
		if lerr != nil {
			return lerr
		}
		c.AccessToken = acc.Access
		if err = fn(*c); errors.Is(err, accurate.ErrAuth) || errors.Is(err, accurate.ErrScope) {
			s.markAccountError(ctx, d.AccountID, err)
		}
	case errors.Is(err, accurate.ErrScope):
		s.markAccountError(ctx, d.AccountID, err)
	case errors.Is(err, accurate.ErrSession):
		d.Session = accurate.Session{}
		nc, _, cerr := s.conn(ctx, d)
		if cerr != nil {
			return cerr
		}
		*c = nc
		if err = fn(*c); errors.Is(err, accurate.ErrSession) || errors.Is(err, accurate.ErrLicense) {
			s.setConnection(ctx, d, err)
		}
	case errors.Is(err, accurate.ErrLicense):
		s.setConnection(ctx, d, err)
	}
	return err
}

// prepare: database aktif, kunci entitas, sync_runs, koneksi. Kegagalan koneksi menutup run sebagai FAILED.
func (s *Service) prepare(ctx context.Context, dbID int64, entity, trigger string, adminID *int64, from, to *time.Time) (*run, accurate.Conn, func(), error) {
	d, err := s.loadDatabase(ctx, s.pool, dbID)
	if err != nil {
		return nil, accurate.Conn{}, nil, err
	}
	if d.Integration != "ACTIVE" {
		return nil, accurate.Conn{}, nil, errSkip
	}
	unlock, err := s.lockEntity(ctx, dbID, entity)
	if err != nil {
		return nil, accurate.Conn{}, nil, err
	}
	r, err := s.openRun(ctx, d, entity, trigger, adminID, from, to)
	if err != nil {
		unlock()
		return nil, accurate.Conn{}, nil, err
	}
	c, _, err := s.conn(ctx, d)
	if err != nil {
		if errors.Is(err, accurate.ErrAuth) || errors.Is(err, accurate.ErrScope) {
			s.markAccountError(ctx, d.AccountID, err)
		}
		if cerr := s.closeRun(ctx, r, "", err); cerr != nil {
			err = errors.Join(err, cerr)
		}
		unlock()
		return nil, accurate.Conn{}, nil, err
	}
	return r, c, unlock, nil
}

// SyncEntity menjalankan satu siklus dokumen 20 §5.2.
func (s *Service) SyncEntity(ctx context.Context, dbID int64, entity accurate.Entity, trigger string, adminID *int64) error {
	r, c, unlock, err := s.prepare(ctx, dbID, string(entity), trigger, adminID, nil, nil)
	if err != nil {
		return err
	}
	defer unlock()
	// Pengaturan wajib diperiksa di dalam run agar kegagalannya tercatat (FAILED, SETTING_REQUIRED) dan tampil
	// di A-02, bukan hanya di antrean job.
	var overlap int64
	err = admin.RequireSetting(ctx, s.pool, "sync.last_update_overlap_minutes", &overlap)
	var since time.Time
	if err == nil {
		since, err = s.since(ctx, r.db, entity, overlap)
	}
	if err == nil {
		switch entity {
		case accurate.Customer:
			err = s.syncCustomers(ctx, r, &c, since)
		case accurate.Item:
			err = s.syncItems(ctx, r, &c)
		default:
			err = s.syncDocuments(ctx, r, &c, entity, since)
		}
	}
	if cerr := s.closeRun(ctx, r, string(entity), err); cerr != nil {
		return errors.Join(err, cerr)
	}
	return err
}

// since = watermark − tumpang tindih. Tanpa watermark: awal backfill_from_date (dokumen yang berubah sejak
// tanggal "Ambil dokumen sejak"; dokumen lama di rentang itu diambil oleh backfill berdasarkan transDate).
func (s *Service) since(ctx context.Context, d *database, e accurate.Entity, overlap int64) (time.Time, error) {
	var wm *time.Time
	var backfill *time.Time
	err := s.pool.QueryRow(ctx, `SELECT (SELECT watermark_last_update FROM sync_cursors WHERE accurate_database_id = $1
		AND entity = $2), backfill_from_date::timestamp FROM accurate_databases WHERE id = $1`, d.ID, string(e)).Scan(&wm, &backfill)
	if err != nil {
		return time.Time{}, err
	}
	if wm != nil {
		return wm.Add(-time.Duration(overlap) * time.Minute), nil
	}
	if backfill != nil && e != accurate.Customer {
		return *backfill, nil
	}
	return time.Time{}, nil
}

// ---- payload mentah ----

// canonical: JSON dengan kunci terurut dan angka apa adanya, agar hash stabil (TD-06).
func canonical(raw json.RawMessage) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return json.Marshal(v)
}

func (s *Service) storeRaw(ctx context.Context, tx pgx.Tx, dbID int64, e accurate.Entity, accurateID int64, raw json.RawMessage) (int64, []byte, error) {
	b, err := canonical(raw)
	if err != nil {
		return 0, nil, dataErr("INVALID_PAYLOAD", "payload bukan JSON: %v", err)
	}
	sum := sha256.Sum256(b)
	var id int64
	err = tx.QueryRow(ctx, `
		WITH ins AS (
		  INSERT INTO accurate_raw_documents (accurate_database_id, entity, accurate_id, payload, payload_hash, source, fetched_at)
		  VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT DO NOTHING RETURNING id)
		SELECT id FROM ins UNION ALL
		SELECT id FROM accurate_raw_documents WHERE accurate_database_id = $1 AND entity = $2 AND accurate_id = $3
		  AND payload_hash = $5
		LIMIT 1`, dbID, string(e), accurateID, b, sum[:], s.ad.Source(), s.now()).Scan(&id)
	return id, sum[:], err
}

var decimalRe = regexp.MustCompile(`^-?[0-9]{1,16}(\.[0-9]{1,6})?$`)

func checkDecimal(field string, v *string) error {
	if v != nil && !decimalRe.MatchString(*v) {
		return dataErr("INVALID_NUMBER", "%s bukan angka: %q", field, *v)
	}
	return nil
}

func checkDate(field, v string) error {
	if _, ok := parseDate(v); !ok {
		return dataErr("INVALID_DATE", "%s bukan tanggal: %q", field, v)
	}
	return nil
}

// doc menjalankan satu dokumen dalam transaksi. Error data dicatat (dengan payload mentah bila ada), error lain
// menghentikan run. Dokumen yang berhasil disimpan menutup error terbukanya sendiri (I3-8, dokumen 25).
func (s *Service) doc(ctx context.Context, r *run, e accurate.Entity, accurateID int64, raw json.RawMessage, fn func(tx pgx.Tx) (outcome, error)) error {
	var o outcome
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		if o, err = fn(tx); err != nil {
			return err
		}
		return s.resolveOpen(ctx, tx, r.db.ID, e, accurateID)
	})
	var de *dataError
	switch {
	case err == nil:
		r.counts.add(o)
		return nil
	case errors.As(err, &de):
		return s.recordError(ctx, r, e, accurateID, raw, err)
	}
	return err
}

// ---- customer dan item ----

func (s *Service) syncCustomers(ctx context.Context, r *run, c *accurate.Conn, since time.Time) error {
	for page := 1; page > 0; {
		var p accurate.Page[accurate.Fetched[accurate.CustomerDoc]]
		err := s.call(ctx, r.db, c, func(c accurate.Conn) (e error) {
			p, e = s.ad.ListCustomersChangedSince(ctx, c, since, page)
			return
		})
		if err != nil {
			return err
		}
		for _, f := range p.Items {
			r.counts.fetched++
			r.seen(f.Value.LastUpdate)
			if err := s.doc(ctx, r, accurate.Customer, f.Value.ID, f.Raw, func(tx pgx.Tx) (outcome, error) { return s.upsertCustomer(ctx, tx, r.db.ID, f) }); err != nil {
				return err
			}
		}
		page = p.Next
	}
	return nil
}

func (s *Service) upsertCustomer(ctx context.Context, tx pgx.Tx, dbID int64, f accurate.Fetched[accurate.CustomerDoc]) (outcome, error) {
	v := f.Value
	if strings.TrimSpace(v.Name) == "" {
		return 0, dataErr("MISSING_FIELD", "customer %d tanpa nama", v.ID)
	}
	rawID, _, err := s.storeRaw(ctx, tx, dbID, accurate.Customer, v.ID, f.Raw)
	if err != nil {
		return 0, err
	}
	var inserted bool
	err = tx.QueryRow(ctx, `
		INSERT INTO accurate_customers (accurate_database_id, accurate_customer_id, customer_no, name, mobile_phone_raw,
		  mobile_phone_e164, whatsapp_no_raw, whatsapp_no_e164, email, category_name, suspended, address, branch_name,
		  accurate_last_update, deleted_in_source, raw_document_id, synced_at)
		VALUES ($1, $2, NULLIF($3, ''), $4, NULLIF($5, ''), NULLIF($6, ''), NULLIF($7, ''), NULLIF($8, ''), NULLIF($9, ''),
		  NULLIF($10, ''), $11, NULLIF($12, ''), NULLIF($13, ''), $14, false, $15, $16)
		ON CONFLICT (accurate_database_id, accurate_customer_id) DO UPDATE SET
		  customer_no = EXCLUDED.customer_no, name = EXCLUDED.name, mobile_phone_raw = EXCLUDED.mobile_phone_raw,
		  mobile_phone_e164 = EXCLUDED.mobile_phone_e164, whatsapp_no_raw = EXCLUDED.whatsapp_no_raw,
		  whatsapp_no_e164 = EXCLUDED.whatsapp_no_e164, email = EXCLUDED.email, category_name = EXCLUDED.category_name,
		  suspended = EXCLUDED.suspended, address = EXCLUDED.address, branch_name = EXCLUDED.branch_name,
		  accurate_last_update = EXCLUDED.accurate_last_update, deleted_in_source = false,
		  raw_document_id = EXCLUDED.raw_document_id, synced_at = EXCLUDED.synced_at
		WHERE accurate_customers.raw_document_id IS DISTINCT FROM EXCLUDED.raw_document_id
		RETURNING xmax = 0`,
		dbID, v.ID, v.CustomerNo, v.Name, v.MobilePhone, phone.NormalizeID(v.MobilePhone), v.WhatsappNo,
		phone.NormalizeID(v.WhatsappNo), v.Email, v.Category, v.Suspended, v.Address, v.Branch, nullTime(v.LastUpdate),
		rawID, s.now()).Scan(&inserted)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return unchanged, nil
	case err != nil:
		return 0, err
	case inserted:
		return created, nil
	}
	return updated, nil
}

func nullTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// syncItems: daftar penuh (tidak ada filter perubahan yang VERIFIED). Item yang tidak lagi ada ditandai
// deleted_in_source setelah semua halaman berhasil.
func (s *Service) syncItems(ctx context.Context, r *run, c *accurate.Conn) error {
	var seen []int64
	for page := 1; page > 0; {
		var p accurate.Page[accurate.Fetched[accurate.ItemDoc]]
		err := s.call(ctx, r.db, c, func(c accurate.Conn) (e error) {
			p, e = s.ad.ListItems(ctx, c, page)
			return
		})
		if err != nil {
			return err
		}
		for _, f := range p.Items {
			r.counts.fetched++
			r.seen(f.Value.LastUpdate)
			seen = append(seen, f.Value.ID)
			if err := s.doc(ctx, r, accurate.Item, f.Value.ID, f.Raw, func(tx pgx.Tx) (outcome, error) { return s.upsertItem(ctx, tx, r.db.ID, f) }); err != nil {
				return err
			}
		}
		page = p.Next
	}
	if seen == nil {
		seen = []int64{}
	}
	_, err := s.pool.Exec(ctx, `UPDATE accurate_items SET deleted_in_source = true, synced_at = $3
		WHERE accurate_database_id = $1 AND NOT deleted_in_source AND NOT (accurate_item_id = ANY($2))`, r.db.ID, seen, s.now())
	return err
}

func (s *Service) upsertItem(ctx context.Context, tx pgx.Tx, dbID int64, f accurate.Fetched[accurate.ItemDoc]) (outcome, error) {
	v := f.Value
	if strings.TrimSpace(v.Name) == "" {
		return 0, dataErr("MISSING_FIELD", "item %d tanpa nama", v.ID)
	}
	if _, _, err := s.storeRaw(ctx, tx, dbID, accurate.Item, v.ID, f.Raw); err != nil {
		return 0, err
	}
	var inserted bool
	err := tx.QueryRow(ctx, `
		INSERT INTO accurate_items (accurate_database_id, accurate_item_id, item_no, name, category_name, suspended,
		  accurate_last_update, deleted_in_source, synced_at)
		VALUES ($1, $2, NULLIF($3, ''), $4, NULLIF($5, ''), $6, $7, false, $8)
		ON CONFLICT (accurate_database_id, accurate_item_id) DO UPDATE SET
		  item_no = EXCLUDED.item_no, name = EXCLUDED.name, category_name = EXCLUDED.category_name,
		  suspended = EXCLUDED.suspended, accurate_last_update = EXCLUDED.accurate_last_update,
		  deleted_in_source = false, synced_at = EXCLUDED.synced_at
		WHERE (accurate_items.item_no, accurate_items.name, accurate_items.category_name, accurate_items.suspended,
		       accurate_items.accurate_last_update, accurate_items.deleted_in_source)
		      IS DISTINCT FROM (EXCLUDED.item_no, EXCLUDED.name, EXCLUDED.category_name, EXCLUDED.suspended,
		       EXCLUDED.accurate_last_update, false)
		RETURNING xmax = 0`, dbID, v.ID, v.ItemNo, v.Name, v.Category, v.Suspended, nullTime(v.LastUpdate), s.now()).Scan(&inserted)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return unchanged, nil
	case err != nil:
		return 0, err
	case inserted:
		return created, nil
	}
	return updated, nil
}

// ---- DO, faktur, retur ----

func (s *Service) syncDocuments(ctx context.Context, r *run, c *accurate.Conn, e accurate.Entity, since time.Time) error {
	for page := 1; page > 0; {
		var p accurate.Page[accurate.Ref]
		err := s.call(ctx, r.db, c, func(c accurate.Conn) (err error) {
			p, err = s.ad.ListChangedSince(ctx, c, e, since, page)
			return
		})
		if err != nil {
			return err
		}
		for _, ref := range p.Items {
			r.counts.fetched++
			r.seen(ref.LastUpdate)
			if err := s.fetchOne(ctx, r, c, e, ref.ID); err != nil {
				return err
			}
		}
		page = p.Next
	}
	return nil
}

// fetchOne mengambil detail satu dokumen lalu memprosesnya. Dokumen yang hilang di antara daftar dan detail
// dilewati; untuk DO, penghapusannya ditangani rekonsiliasi (§5.4).
func (s *Service) fetchOne(ctx context.Context, r *run, c *accurate.Conn, e accurate.Entity, id int64) error {
	var fn func(tx pgx.Tx) (outcome, error)
	var raw json.RawMessage
	err := s.call(ctx, r.db, c, func(c accurate.Conn) error {
		switch e {
		case accurate.DeliveryOrder:
			f, err := s.ad.GetDeliveryOrder(ctx, c, id)
			fn, raw = func(tx pgx.Tx) (outcome, error) { return s.processDO(ctx, tx, r.db.ID, f) }, f.Raw
			return err
		case accurate.SalesInvoice:
			f, err := s.ad.GetSalesInvoice(ctx, c, id)
			fn, raw = func(tx pgx.Tx) (outcome, error) { return s.processInvoice(ctx, tx, r.db.ID, f) }, f.Raw
			return err
		case accurate.SalesReturn:
			f, err := s.ad.GetSalesReturn(ctx, c, id)
			fn, raw = func(tx pgx.Tx) (outcome, error) { return s.processReturn(ctx, tx, r.db.ID, f) }, f.Raw
			return err
		}
		return fmt.Errorf("entitas %s tidak didukung", e)
	})
	if errors.Is(err, accurate.ErrNotFound) {
		r.counts.unchanged++
		return nil
	}
	if err != nil {
		return err
	}
	return s.doc(ctx, r, e, id, raw, fn)
}

func validateDO(v accurate.DeliveryOrderDoc) error {
	if strings.TrimSpace(v.Number) == "" {
		return dataErr("MISSING_FIELD", "DO %d tanpa nomor", v.ID)
	}
	if err := checkDate("trans_date", v.TransDate); err != nil {
		return err
	}
	if err := checkDecimal("header_cash_discount", v.HeaderCashDiscount); err != nil {
		return err
	}
	for i, l := range v.Lines {
		q := l.Quantity
		if err := checkDecimal(fmt.Sprintf("lines[%d].quantity", i), &q); err != nil {
			return err
		}
		for name, p := range map[string]*string{"unit_price": l.UnitPrice, "disc_percent": l.DiscPercent,
			"cash_discount": l.CashDiscount, "tax_amount": l.TaxAmount, "tax_base_amount": l.TaxBase} {
			if err := checkDecimal(fmt.Sprintf("lines[%d].%s", i, name), p); err != nil {
				return err
			}
		}
	}
	return nil
}

// processDO: revisi baru bila hash berbeda (L2). Kolom hasil hitung baris dan evaluasi DO diisi mesin poin (I-3);
// last_evaluated_at = NULL menandai DO yang perlu dievaluasi.
func (s *Service) processDO(ctx context.Context, tx pgx.Tx, dbID int64, f accurate.Fetched[accurate.DeliveryOrderDoc]) (outcome, error) {
	v := f.Value
	if err := validateDO(v); err != nil {
		return 0, err
	}
	rawID, hash, err := s.storeRaw(ctx, tx, dbID, accurate.DeliveryOrder, v.ID, f.Raw)
	if err != nil {
		return 0, err
	}
	var doID int64
	var rev int
	var deleted bool
	err = tx.QueryRow(ctx, `SELECT id, current_revision_no, deleted_in_source FROM delivery_orders
		WHERE accurate_database_id = $1 AND accurate_do_id = $2 FOR UPDATE`, dbID, v.ID).Scan(&doID, &rev, &deleted)
	isNew := errors.Is(err, pgx.ErrNoRows)
	if err != nil && !isNew {
		return 0, err
	}
	change := "CREATED"
	if !isNew {
		var same bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM delivery_order_revisions WHERE delivery_order_id = $1
			AND payload_hash = $2)`, doID, hash).Scan(&same); err != nil {
			return 0, err
		}
		if same {
			if deleted {
				return 0, dataErr("DO_REAPPEARED", "DO %s muncul lagi dengan isi revisi lama", v.Number)
			}
			return unchanged, nil
		}
		if change, err = changeType(ctx, tx, doID, rev, v); err != nil {
			return 0, err
		}
	}
	now := s.now()
	if isNew {
		err = tx.QueryRow(ctx, `
			INSERT INTO delivery_orders (public_id, accurate_database_id, accurate_do_id, do_number, trans_date, trans_date_raw,
			  accurate_customer_id, customer_no, status, approval_status, currency_code, inclusive_tax, taxable,
			  header_cash_discount, accurate_last_update, current_revision_no, first_seen_at)
			VALUES ($1, $2, $3, $4, $5::date, $16, $6, NULLIF($7, ''), NULLIF($8, ''), NULLIF($9, ''), NULLIF($10, ''), $11, $12,
			  $13::numeric, $14, 1, $15) RETURNING id`,
			uuid.New(), dbID, v.ID, v.Number, v.TransDate, nullID(v.CustomerID), v.CustomerNo, v.Status, v.ApprovalStatus,
			v.Currency, v.InclusiveTax, v.Taxable, v.HeaderCashDiscount, nullTime(v.LastUpdate), now, v.TransDate).Scan(&doID)
	} else {
		_, err = tx.Exec(ctx, `
			UPDATE delivery_orders SET do_number = $2, trans_date = $3::date, trans_date_raw = $14, accurate_customer_id = $4,
			  customer_no = NULLIF($5, ''), status = NULLIF($6, ''), approval_status = NULLIF($7, ''),
			  currency_code = NULLIF($8, ''), inclusive_tax = $9, taxable = $10, header_cash_discount = $11::numeric,
			  accurate_last_update = $12, current_revision_no = $13, deleted_in_source = false, last_evaluated_at = NULL
			WHERE id = $1`, doID, v.Number, v.TransDate, nullID(v.CustomerID), v.CustomerNo, v.Status, v.ApprovalStatus,
			v.Currency, v.InclusiveTax, v.Taxable, v.HeaderCashDiscount, nullTime(v.LastUpdate), rev+1, v.TransDate)
	}
	if err != nil {
		return 0, err
	}
	var revID int64
	if err := tx.QueryRow(ctx, `INSERT INTO delivery_order_revisions (delivery_order_id, revision_no, raw_document_id,
		payload_hash, change_type, accurate_customer_id, status, approval_status, detected_at)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), NULLIF($8, ''), $9) RETURNING id`,
		doID, rev+1, rawID, hash, change, nullID(v.CustomerID), v.Status, v.ApprovalStatus, now).Scan(&revID); err != nil {
		return 0, err
	}
	if err := insertDOLines(ctx, tx, revID, v.Lines); err != nil {
		return 0, err
	}
	if err := s.queueEvaluation(ctx, tx, dbID, "SYNC", doID); err != nil {
		return 0, err
	}
	if isNew {
		if err := s.resolveLate(ctx, tx, dbID, v.Number); err != nil {
			return 0, err
		}
		return created, nil
	}
	return updated, nil
}

// queueEvaluation: DO yang dokumennya berubah ditandai belum dievaluasi dan, bila pemrosesan poin database
// berjalan, diantrekan ke points.evaluate_do dalam transaksi yang sama (dokumen 20 §3.1, §5.2 langkah 5).
// Database dengan poin dijeda diproses points.evaluate_batch saat jeda dibuka (TD-25).
func (s *Service) queueEvaluation(ctx context.Context, tx pgx.Tx, dbID int64, reason string, doIDs ...int64) error {
	ids := make([]int64, 0, len(doIDs))
	for _, id := range doIDs {
		if id != 0 && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE delivery_orders SET last_evaluated_at = NULL WHERE id = ANY($1)`, ids); err != nil {
		return err
	}
	var status string
	if err := tx.QueryRow(ctx, `SELECT point_processing_status FROM accurate_databases WHERE id = $1`, dbID).Scan(&status); err != nil {
		return err
	}
	if status != "RUNNING" || s.eval == nil {
		return nil
	}
	return s.eval.Enqueue(ctx, tx, reason, ids...)
}

func insertDOLines(ctx context.Context, tx pgx.Tx, revID int64, lines []accurate.DOLine) error {
	for i, l := range lines {
		if _, err := tx.Exec(ctx, `INSERT INTO delivery_order_lines (revision_id, line_no, accurate_line_id, accurate_item_id,
			item_no, item_name, quantity, unit_name, unit_price, disc_percent, cash_discount, tax_amount, tax_base_amount)
			VALUES ($1, $2, $3, $4, NULLIF($5, ''), NULLIF($6, ''), $7::numeric, NULLIF($8, ''), $9::numeric, $10::numeric,
			  $11::numeric, $12::numeric, $13::numeric)`,
			revID, i+1, l.LineID, l.ItemID, l.ItemNo, l.ItemName, l.Quantity, l.Unit, l.UnitPrice, l.DiscPercent,
			l.CashDiscount, l.TaxAmount, l.TaxBase); err != nil {
			return err
		}
	}
	return nil
}

// changeType: STATUS bila hanya status/persetujuan yang berubah; selain itu UPDATED.
func changeType(ctx context.Context, tx pgx.Tx, doID int64, rev int, v accurate.DeliveryOrderDoc) (string, error) {
	var headerSame, statusSame bool
	err := tx.QueryRow(ctx, `SELECT
		  (do_number, trans_date, accurate_customer_id, customer_no, currency_code, inclusive_tax, taxable, header_cash_discount)
		    IS NOT DISTINCT FROM ($2, $3::date, $4::bigint, NULLIF($5, ''), NULLIF($6, ''), $7::boolean, $8::boolean, $9::numeric),
		  (status, approval_status) IS NOT DISTINCT FROM (NULLIF($10, ''), NULLIF($11, ''))
		FROM delivery_orders WHERE id = $1`, doID, v.Number, v.TransDate, nullID(v.CustomerID), v.CustomerNo, v.Currency,
		v.InclusiveTax, v.Taxable, v.HeaderCashDiscount, v.Status, v.ApprovalStatus).Scan(&headerSame, &statusSame)
	if err != nil || !headerSame || statusSame {
		return "UPDATED", err
	}
	// Bandingkan baris revisi terakhir dengan baris baru tanpa menyimpannya dulu.
	var n int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM delivery_order_lines l JOIN delivery_order_revisions r ON r.id = l.revision_id
		WHERE r.delivery_order_id = $1 AND r.revision_no = $2`, doID, rev).Scan(&n); err != nil {
		return "", err
	}
	if n != len(v.Lines) {
		return "UPDATED", nil
	}
	for i, l := range v.Lines {
		var same bool
		err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM delivery_order_lines l JOIN delivery_order_revisions r ON r.id = l.revision_id
			WHERE r.delivery_order_id = $1 AND r.revision_no = $2 AND l.line_no = $3
			  AND (l.accurate_line_id, l.accurate_item_id, l.quantity, l.unit_name, l.unit_price, l.disc_percent, l.cash_discount,
			       l.tax_amount, l.tax_base_amount)
			  IS NOT DISTINCT FROM ($4::bigint, $5::bigint, $6::numeric, NULLIF($7, ''), $8::numeric, $9::numeric, $10::numeric,
			       $11::numeric, $12::numeric))`,
			doID, rev, i+1, l.LineID, l.ItemID, l.Quantity, l.Unit, l.UnitPrice, l.DiscPercent, l.CashDiscount, l.TaxAmount,
			l.TaxBase).Scan(&same)
		if err != nil {
			return "", err
		}
		if !same {
			return "UPDATED", nil
		}
	}
	return "STATUS", nil
}

func nullID(id int64) *int64 {
	if id == 0 {
		return nil
	}
	return &id
}

// resolveDO mencocokkan nomor DO di database yang sama (dokumen 20 §5.3, EC-R9). ambiguous = cocok lebih dari satu.
func resolveDO(ctx context.Context, tx pgx.Tx, dbID int64, number string) (id *int64, ambiguous bool, err error) {
	if strings.TrimSpace(number) == "" {
		return nil, false, nil
	}
	rows, err := tx.Query(ctx, `SELECT id FROM delivery_orders WHERE accurate_database_id = $1 AND do_number = $2 LIMIT 2`, dbID, number)
	if err != nil {
		return nil, false, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, false, err
	}
	switch len(ids) {
	case 0:
		return nil, false, nil
	case 1:
		return &ids[0], false, nil
	}
	return nil, true, nil
}

// resolveLate: faktur atau retur yang tersinkron lebih dulu dari DO-nya dihubungkan saat DO datang (urutan
// entitas tidak saling menunggu, §5.1).
func (s *Service) resolveLate(ctx context.Context, tx pgx.Tx, dbID int64, number string) error {
	id, amb, err := resolveDO(ctx, tx, dbID, number)
	if err != nil || id == nil || amb {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE sales_invoice_lines l SET delivery_order_id = $3 FROM sales_invoices i
		WHERE l.sales_invoice_id = i.id AND i.accurate_database_id = $1 AND l.delivery_order_number = $2
		  AND l.delivery_order_id IS NULL`, dbID, number, *id); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE sales_returns SET delivery_order_id = $3,
		  review_status = CASE WHEN review_status = 'PENDING_REVIEW' THEN 'NOT_REQUIRED' ELSE review_status END
		WHERE accurate_database_id = $1 AND delivery_order_number = $2 AND delivery_order_id IS NULL`, dbID, number, *id)
	return err
}

func (s *Service) processInvoice(ctx context.Context, tx pgx.Tx, dbID int64, f accurate.Fetched[accurate.SalesInvoiceDoc]) (outcome, error) {
	v := f.Value
	if strings.TrimSpace(v.Number) == "" {
		return 0, dataErr("MISSING_FIELD", "faktur %d tanpa nomor", v.ID)
	}
	if err := checkDate("trans_date", v.TransDate); err != nil {
		return 0, err
	}
	if v.LastPaymentDate != nil && *v.LastPaymentDate != "" {
		if err := checkDate("last_payment_date", *v.LastPaymentDate); err != nil {
			return 0, err
		}
	}
	for _, x := range []struct {
		n string
		v *string
	}{{"total_amount", v.TotalAmount}, {"prime_owing", v.PrimeOwing}} {
		if err := checkDecimal(x.n, x.v); err != nil {
			return 0, err
		}
	}
	for i, l := range v.Lines {
		if err := checkDecimal(fmt.Sprintf("lines[%d].quantity", i), l.Quantity); err != nil {
			return 0, err
		}
		if err := checkDecimal(fmt.Sprintf("lines[%d].amount", i), l.Amount); err != nil {
			return 0, err
		}
	}
	rawID, _, err := s.storeRaw(ctx, tx, dbID, accurate.SalesInvoice, v.ID, f.Raw)
	if err != nil {
		return 0, err
	}
	var id int64
	var inserted bool
	err = tx.QueryRow(ctx, `
		INSERT INTO sales_invoices (accurate_database_id, accurate_invoice_id, invoice_number, trans_date, accurate_customer_id,
		  status_name, total_amount, prime_owing, last_payment_date, accurate_last_update, raw_document_id, synced_at)
		VALUES ($1, $2, $3, $4::date, $5, NULLIF($6, ''), $7::numeric, $8::numeric, NULLIF($9, '')::date, $10, $11, $12)
		ON CONFLICT (accurate_database_id, accurate_invoice_id) DO UPDATE SET
		  invoice_number = EXCLUDED.invoice_number, trans_date = EXCLUDED.trans_date,
		  accurate_customer_id = EXCLUDED.accurate_customer_id, status_name = EXCLUDED.status_name,
		  total_amount = EXCLUDED.total_amount, prime_owing = EXCLUDED.prime_owing,
		  last_payment_date = EXCLUDED.last_payment_date, accurate_last_update = EXCLUDED.accurate_last_update,
		  deleted_in_source = false, raw_document_id = EXCLUDED.raw_document_id, synced_at = EXCLUDED.synced_at
		WHERE sales_invoices.raw_document_id IS DISTINCT FROM EXCLUDED.raw_document_id
		RETURNING id, xmax = 0`, dbID, v.ID, v.Number, v.TransDate, nullID(v.CustomerID), v.StatusName, v.TotalAmount,
		v.PrimeOwing, deref(v.LastPaymentDate), nullTime(v.LastUpdate), rawID, s.now()).Scan(&id, &inserted)
	if errors.Is(err, pgx.ErrNoRows) {
		return unchanged, nil
	}
	if err != nil {
		return 0, err
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT delivery_order_id FROM sales_invoice_lines WHERE sales_invoice_id = $1
		AND delivery_order_id IS NOT NULL`, id)
	if err != nil {
		return 0, err
	}
	affected, err := pgx.CollectRows(rows, pgx.RowTo[int64]) // DO yang dulu ditunjuk faktur ini ikut dievaluasi
	if err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM sales_invoice_lines WHERE sales_invoice_id = $1`, id); err != nil {
		return 0, err
	}
	var ambiguous []string
	for i, l := range v.Lines {
		doID, amb, err := resolveDO(ctx, tx, dbID, l.DONumber)
		if err != nil {
			return 0, err
		}
		if amb {
			ambiguous = append(ambiguous, l.DONumber)
		}
		if doID != nil {
			affected = append(affected, *doID)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO sales_invoice_lines (sales_invoice_id, line_no, accurate_item_id, quantity, amount,
			delivery_order_number, delivery_order_id) VALUES ($1, $2, $3, $4::numeric, $5::numeric, NULLIF($6, ''), $7)`,
			id, i+1, l.ItemID, l.Quantity, l.Amount, l.DONumber, doID); err != nil {
			return 0, err
		}
	}
	if len(ambiguous) > 0 {
		// Faktur tetap tersimpan; baris dengan nomor DO ganda menunggu tinjauan Finance (dokumen 20 §5.3).
		if err := s.noteDocError(ctx, tx, dbID, accurate.SalesInvoice, v.ID, rawID, "DO_REFERENCE_AMBIGUOUS",
			"nomor DO cocok dengan lebih dari satu DO: "+strings.Join(ambiguous, ", ")); err != nil {
			return 0, err
		}
	}
	if err := s.queueEvaluation(ctx, tx, dbID, "INVOICE", affected...); err != nil {
		return 0, err
	}
	if inserted {
		return created, nil
	}
	return updated, nil
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// noteDocError mencatat masalah dokumen yang tetap tersimpan (tidak menggagalkan run). Baris sync_record_errors
// butuh sync_run_id; dipakai run yang sedang berjalan untuk database dan entitas ini.
func (s *Service) noteDocError(ctx context.Context, tx pgx.Tx, dbID int64, e accurate.Entity, accurateID, rawID int64, code, msg string) error {
	var runID int64
	err := tx.QueryRow(ctx, `SELECT id FROM sync_runs WHERE accurate_database_id = $1 AND status = 'RUNNING'
		AND entity IN ($2, 'RECONCILE_DELIVERY_ORDER') ORDER BY id DESC LIMIT 1`, dbID, string(e)).Scan(&runID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := s.supersedeOpen(ctx, tx, dbID, e, accurateID); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO sync_record_errors (sync_run_id, accurate_database_id, entity, accurate_id, error_code,
		message, raw_document_id) VALUES ($1, $2, $3, $4, $5, $6, $7)`, runID, dbID, string(e), accurateID, code, msg, rawID)
	return err
}

func (s *Service) processReturn(ctx context.Context, tx pgx.Tx, dbID int64, f accurate.Fetched[accurate.SalesReturnDoc]) (outcome, error) {
	v := f.Value
	if strings.TrimSpace(v.Number) == "" {
		return 0, dataErr("MISSING_FIELD", "retur %d tanpa nomor", v.ID)
	}
	if err := checkDate("trans_date", v.TransDate); err != nil {
		return 0, err
	}
	for i, l := range v.Lines {
		q := l.Quantity
		if err := checkDecimal(fmt.Sprintf("lines[%d].quantity", i), &q); err != nil {
			return 0, err
		}
	}
	rawID, _, err := s.storeRaw(ctx, tx, dbID, accurate.SalesReturn, v.ID, f.Raw)
	if err != nil {
		return 0, err
	}
	doID, err := returnDO(ctx, tx, dbID, v)
	if err != nil {
		return 0, err
	}
	// DO yang dulu ditunjuk retur ini (referensi Accurate atau penautan admin) ikut dievaluasi: nilai retur bisa
	// hilang darinya.
	var prevDO, linked *int64
	prevStatus := ""
	if err := tx.QueryRow(ctx, `SELECT delivery_order_id, linked_delivery_order_id, review_status FROM sales_returns
		WHERE accurate_database_id = $1 AND accurate_return_id = $2 FOR UPDATE`, dbID, v.ID).
		Scan(&prevDO, &linked, &prevStatus); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	review, err := returnReview(ctx, tx, dbID, v, doID, prevStatus)
	if err != nil {
		return 0, err
	}
	// Penautan admin (linked_delivery_order_id) tidak pernah ditimpa sinkron (RV-3, dokumen 27 §4.2). Baris INSERT
	// tidak pernah REVIEWED/IGNORED (retur baru belum ditinjau): CHECK sales_returns_reviewed diperiksa pada baris
	// usulan sebelum ON CONFLICT, jadi status tinjau yang dipertahankan hanya dipakai di DO UPDATE.
	var id int64
	var inserted bool
	err = tx.QueryRow(ctx, `
		INSERT INTO sales_returns (accurate_database_id, accurate_return_id, return_number, trans_date, accurate_customer_id,
		  return_type, invoice_number, delivery_order_number, delivery_order_id, review_status, review_since,
		  accurate_last_update, raw_document_id, synced_at)
		VALUES ($1, $2, $3, $4::date, $5, NULLIF($6, ''), NULLIF($7, ''), NULLIF($8, ''), $9,
		  CASE WHEN $10::text IN ('REVIEWED', 'IGNORED') THEN 'NOT_REQUIRED' ELSE $10::text END,
		  CASE WHEN $10::text = 'PENDING_REVIEW' THEN $13::timestamptz END, $11, $12, $13)
		ON CONFLICT (accurate_database_id, accurate_return_id) DO UPDATE SET
		  return_number = EXCLUDED.return_number, trans_date = EXCLUDED.trans_date,
		  accurate_customer_id = EXCLUDED.accurate_customer_id, return_type = EXCLUDED.return_type,
		  invoice_number = EXCLUDED.invoice_number, delivery_order_number = EXCLUDED.delivery_order_number,
		  delivery_order_id = EXCLUDED.delivery_order_id, review_status = $10::text,
		  review_since = CASE WHEN $10::text = 'PENDING_REVIEW'
		                      THEN COALESCE(sales_returns.review_since, $13::timestamptz) END,
		  accurate_last_update = EXCLUDED.accurate_last_update, deleted_in_source = false,
		  raw_document_id = EXCLUDED.raw_document_id, synced_at = EXCLUDED.synced_at
		WHERE sales_returns.raw_document_id IS DISTINCT FROM EXCLUDED.raw_document_id
		RETURNING id, xmax = 0`, dbID, v.ID, v.Number, v.TransDate, nullID(v.CustomerID), v.ReturnType, v.InvoiceNumber,
		v.DONumber, doID, review, nullTime(v.LastUpdate), rawID, s.now()).Scan(&id, &inserted)
	if errors.Is(err, pgx.ErrNoRows) {
		return unchanged, nil
	}
	if err != nil {
		return 0, err
	}
	if linked != nil && doID != nil && prevDO == nil {
		// Accurate kini menyebut DO sendiri: referensi Accurate yang dipakai, penautan admin tidak berlaku lagi.
		var linkedPub, doPub uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT (SELECT public_id FROM delivery_orders WHERE id = $1),
			(SELECT public_id FROM delivery_orders WHERE id = $2)`, *linked, *doID).Scan(&linkedPub, &doPub); err != nil {
			return 0, err
		}
		if err := admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "SYSTEM", Action: "sales_return.link_superseded",
			EntityType: "sales_return", EntityID: s.retIDs.UUID(id).String(), DBID: &dbID,
			Before: map[string]any{"linked_delivery_order_id": linkedPub},
			After:  map[string]any{"accurate_delivery_order_id": doPub}}); err != nil {
			return 0, err
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM sales_return_lines WHERE sales_return_id = $1`, id); err != nil {
		return 0, err
	}
	for i, l := range v.Lines {
		if _, err := tx.Exec(ctx, `INSERT INTO sales_return_lines (sales_return_id, line_no, accurate_item_id, quantity)
			VALUES ($1, $2, $3, $4::numeric)`, id, i+1, l.ItemID, l.Quantity); err != nil {
			return 0, err
		}
	}
	if err := s.queueEvaluation(ctx, tx, dbID, "RETURN", deref64(prevDO), deref64(doID), deref64(linked)); err != nil {
		return 0, err
	}
	if inserted {
		return created, nil
	}
	return updated, nil
}

// returnReview: status tinjauan retur setelah sinkron.
//   - Accurate menyebut DO: tidak perlu ditinjau (REVIEWED tetap REVIEWED sebagai jejak penautan).
//   - Tanpa DO: keputusan admin (REVIEWED, IGNORED) dipertahankan. Selain itu masuk antrean, kecuali retur tidak
//     memuat produk program dan perhitungan poin database berjalan (RV-4, I3b-8): selama poin dijeda produk program
//     belum tentu ada, padahal konfigurasi pertama boleh berlaku mundur (PP-5).
func returnReview(ctx context.Context, tx pgx.Tx, dbID int64, v accurate.SalesReturnDoc, doID *int64, prev string) (string, error) {
	if doID != nil {
		if prev == "REVIEWED" {
			return prev, nil
		}
		return "NOT_REQUIRED", nil
	}
	if prev == "REVIEWED" || prev == "IGNORED" {
		return prev, nil
	}
	items := make([]int64, 0, len(v.Lines))
	for _, l := range v.Lines {
		items = append(items, l.ItemID)
	}
	// Produk program pada periode mana pun yang dimulai sebelum tanggal retur: DO asalnya bertanggal sebelum retur,
	// jadi periode yang sudah berakhir pun bisa berlaku.
	var autoClose bool
	err := tx.QueryRow(ctx, `SELECT d.point_processing_status = 'RUNNING' AND NOT EXISTS (
		  SELECT 1 FROM eligible_products e JOIN loyalty_programs p ON p.id = e.program_id
		  WHERE e.accurate_database_id = d.id AND e.accurate_item_id = ANY($2) AND p.status IN ('ACTIVE', 'ENDED')
		    AND e.effective_from <= $3::date)
		FROM accurate_databases d WHERE d.id = $1`, dbID, items, v.TransDate).Scan(&autoClose)
	if err != nil {
		return "", err
	}
	if autoClose {
		return "NOT_REQUIRED", nil
	}
	return "PENDING_REVIEW", nil // retur tanpa referensi atau referensi ganda (EC-R4, EC-R5)
}

// returnDO: nomor DO pada retur; bila kosong, lewat faktur di database yang sama, hanya jika item retur
// menunjuk tepat satu DO pada faktur itu (dokumen 20 §5.3).
func returnDO(ctx context.Context, tx pgx.Tx, dbID int64, v accurate.SalesReturnDoc) (*int64, error) {
	if strings.TrimSpace(v.DONumber) != "" {
		id, _, err := resolveDO(ctx, tx, dbID, v.DONumber)
		return id, err
	}
	if strings.TrimSpace(v.InvoiceNumber) == "" {
		return nil, nil
	}
	items := make([]int64, 0, len(v.Lines))
	for _, l := range v.Lines {
		items = append(items, l.ItemID)
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT l.delivery_order_id FROM sales_invoices i
		JOIN sales_invoice_lines l ON l.sales_invoice_id = i.id
		WHERE i.accurate_database_id = $1 AND i.invoice_number = $2 AND l.accurate_item_id = ANY($3)
		  AND l.delivery_order_id IS NOT NULL LIMIT 2`, dbID, v.InvoiceNumber, items)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil || len(ids) != 1 {
		return nil, err
	}
	return &ids[0], nil
}

// ---- rentang (backfill, sinkron ulang) dan rekonsiliasi ----

func (s *Service) collectIDs(ctx context.Context, r *run, c *accurate.Conn, from, to time.Time) ([]int64, error) {
	var ids []int64
	for page := 1; page > 0; {
		var p accurate.Page[int64]
		err := s.call(ctx, r.db, c, func(c accurate.Conn) (e error) {
			p, e = s.ad.ListDeliveryOrderIDs(ctx, c, from, to, page)
			return
		})
		if err != nil {
			return nil, err
		}
		ids = append(ids, p.Items...)
		page = p.Next
	}
	return ids, nil
}

// SyncRange: DO dengan transDate dalam rentang (dokumen 20 §5.5). Watermark tidak diubah.
func (s *Service) SyncRange(ctx context.Context, dbID int64, from, to time.Time, trigger string, adminID *int64) error {
	r, c, unlock, err := s.prepare(ctx, dbID, string(accurate.DeliveryOrder), trigger, adminID, &from, &to)
	if err != nil {
		return err
	}
	defer unlock()
	ids, err := s.collectIDs(ctx, r, &c, from, to)
	for _, id := range ids {
		r.counts.fetched++
		if err = s.fetchOne(ctx, r, &c, accurate.DeliveryOrder, id); err != nil {
			break
		}
	}
	if cerr := s.closeRun(ctx, r, "", err); cerr != nil {
		return errors.Join(err, cerr)
	}
	return err
}

// Reconcile membandingkan ID DO di Accurate dan lokal untuk jendela transDate (dokumen 20 §5.4). DO lokal yang
// tidak ada di daftar dicek sekali lagi; hanya bila Accurate menyatakan tidak ada, DO ditandai terhapus.
func (s *Service) Reconcile(ctx context.Context, dbID int64, windowDays int) error {
	to := s.today()
	from := to.AddDate(0, 0, -(windowDays - 1))
	d, err := s.loadDatabase(ctx, s.pool, dbID)
	if err != nil {
		return err
	}
	if d.Integration != "ACTIVE" {
		return errSkip
	}
	// Kunci entitas DO juga: rekonsiliasi tidak boleh berjalan bersamaan dengan sinkron DO database yang sama.
	unlockDO, err := s.lockEntity(ctx, dbID, string(accurate.DeliveryOrder))
	if err != nil {
		return err
	}
	defer unlockDO()
	r, c, unlock, err := s.prepare(ctx, dbID, entityReconcile, "RECONCILE", nil, &from, &to)
	if err != nil {
		return err
	}
	defer unlock()
	err = s.reconcile(ctx, r, &c, from, to)
	if cerr := s.closeRun(ctx, r, "", err); cerr != nil {
		return errors.Join(err, cerr)
	}
	return err
}

func (s *Service) reconcile(ctx context.Context, r *run, c *accurate.Conn, from, to time.Time) error {
	remote, err := s.collectIDs(ctx, r, c, from, to)
	if err != nil {
		return err
	}
	rows, err := s.pool.Query(ctx, `SELECT accurate_do_id FROM delivery_orders WHERE accurate_database_id = $1
		AND trans_date BETWEEN $2 AND $3 AND NOT deleted_in_source`, r.db.ID, from, to)
	if err != nil {
		return err
	}
	local, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	inRemote := make(map[int64]bool, len(remote))
	for _, id := range remote {
		inRemote[id] = true
	}
	inLocal := make(map[int64]bool, len(local))
	for _, id := range local {
		inLocal[id] = true
		if inRemote[id] {
			continue
		}
		r.counts.fetched++
		var f accurate.Fetched[accurate.DeliveryOrderDoc]
		err := s.call(ctx, r.db, c, func(c accurate.Conn) (e error) {
			f, e = s.ad.GetDeliveryOrder(ctx, c, id)
			return
		})
		switch {
		case errors.Is(err, accurate.ErrNotFound):
			if err := s.doc(ctx, r, accurate.DeliveryOrder, id, nil, func(tx pgx.Tx) (outcome, error) { return s.markDeleted(ctx, tx, r.db.ID, id) }); err != nil {
				return err
			}
		case err != nil:
			return err
		default:
			if err := s.doc(ctx, r, accurate.DeliveryOrder, id, f.Raw, func(tx pgx.Tx) (outcome, error) { return s.processDO(ctx, tx, r.db.ID, f) }); err != nil {
				return err
			}
		}
	}
	// DO di Accurate yang belum ada di lokal (terlewat sinkron) diambil sekarang.
	for _, id := range remote {
		if inLocal[id] {
			continue
		}
		var exists bool
		if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM delivery_orders WHERE accurate_database_id = $1
			AND accurate_do_id = $2)`, r.db.ID, id).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		r.counts.fetched++
		if err := s.fetchOne(ctx, r, c, accurate.DeliveryOrder, id); err != nil {
			return err
		}
	}
	return nil
}

// markDeleted: revisi DELETED tanpa payload; mesin poin mengevaluasinya dengan target 0 (EC-D6).
func (s *Service) markDeleted(ctx context.Context, tx pgx.Tx, dbID, accurateID int64) (outcome, error) {
	var doID int64
	var rev int
	var deleted bool
	err := tx.QueryRow(ctx, `SELECT id, current_revision_no, deleted_in_source FROM delivery_orders
		WHERE accurate_database_id = $1 AND accurate_do_id = $2 FOR UPDATE`, dbID, accurateID).Scan(&doID, &rev, &deleted)
	if err != nil {
		return 0, err
	}
	if deleted {
		return unchanged, nil
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("DELETED|%d|%d", doID, rev+1)))
	if _, err := tx.Exec(ctx, `INSERT INTO delivery_order_revisions (delivery_order_id, revision_no, payload_hash, change_type, detected_at)
		VALUES ($1, $2, $3, 'DELETED', $4)`, doID, rev+1, sum[:], s.now()); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `UPDATE delivery_orders SET deleted_in_source = true, current_revision_no = $2, last_evaluated_at = NULL
		WHERE id = $1`, doID, rev+1); err != nil {
		return 0, err
	}
	return updated, s.queueEvaluation(ctx, tx, dbID, "DELETED", doID)
}

func deref64(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}
