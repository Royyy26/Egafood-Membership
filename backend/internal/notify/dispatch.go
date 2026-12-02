package notify

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/jobs"
)

// Kategori notifikasi = tiga jenis pengaturan pemberitahuan (RN-1).
const (
	CategoryPoints     = "POINTS_TRANSACTIONS"
	CategoryRedemption = "REDEMPTION"
	CategoryProgram    = "PROGRAM_INFO"
)

// Konfigurasi teknis job (bukan data bisnis).
const (
	dispatchInterval = 30 * time.Second
	reminderInterval = 24 * time.Hour
	dispatchPage     = 100
	maxEventAttempts = 5
	// Push hanya untuk kabar yang masih baru; notifikasi lama tetap di kotak tanpa push.
	pushWindow = 24 * time.Hour
)

type DispatchArgs struct{}

func (DispatchArgs) Kind() string { return "outbox.dispatch" }

type ReminderArgs struct{}

func (ReminderArgs) Kind() string { return "points.expiry_reminder" }

func (s *Service) Workers(w *river.Workers) error {
	if err := river.AddWorkerSafely(w, &dispatchWorker{s: s}); err != nil {
		return err
	}
	return river.AddWorkerSafely(w, &reminderWorker{s: s})
}

func Periodic() []*river.PeriodicJob {
	every := func(d time.Duration, args river.JobArgs) *river.PeriodicJob {
		return river.NewPeriodicJob(river.PeriodicInterval(d),
			func() (river.JobArgs, *river.InsertOpts) {
				return args, &river.InsertOpts{UniqueOpts: jobs.ActiveUnique}
			}, &river.PeriodicJobOpts{RunOnStart: true})
	}
	return []*river.PeriodicJob{every(dispatchInterval, DispatchArgs{}), every(reminderInterval, ReminderArgs{})}
}

type dispatchWorker struct {
	river.WorkerDefaults[DispatchArgs]
	s *Service
}

func (w *dispatchWorker) Work(ctx context.Context, _ *river.Job[DispatchArgs]) error {
	if _, err := w.s.Dispatch(ctx); err != nil {
		return err
	}
	_, err := w.s.SendPending(ctx)
	return err
}

type reminderWorker struct {
	river.WorkerDefaults[ReminderArgs]
	s *Service
}

func (w *reminderWorker) Work(ctx context.Context, _ *river.Job[ReminderArgs]) error {
	_, err := w.s.QueueExpiryReminders(ctx)
	return err
}

// ---- event → notifikasi ----

type event struct {
	id        int64
	kind      string
	aggType   string
	aggID     int64
	payload   map[string]any
	createdAt time.Time
}

// message: hasil template satu event.
type message struct {
	userID   int64
	typ      string
	category string
	title    string
	body     string
	target   *target
}

// Dispatch mengubah event outbox yang belum terbit menjadi notifikasi (satu event paling banyak satu notifikasi,
// dijaga UNIQUE outbox_event_id). Event tanpa penerima member ditandai terbit tanpa notifikasi.
func (s *Service) Dispatch(ctx context.Context) (int, error) {
	total := 0
	for {
		n := 0
		err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
			rows, err := tx.Query(ctx, `SELECT id, event_type, aggregate_type, aggregate_id, payload, created_at
				FROM outbox_events WHERE published_at IS NULL AND attempts < $1 ORDER BY id LIMIT $2
				FOR UPDATE SKIP LOCKED`, maxEventAttempts, dispatchPage)
			if err != nil {
				return err
			}
			evs, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (event, error) {
				var e event
				var raw []byte
				if err := r.Scan(&e.id, &e.kind, &e.aggType, &e.aggID, &raw, &e.createdAt); err != nil {
					return e, err
				}
				return e, json.Unmarshal(raw, &e.payload)
			})
			if err != nil {
				return err
			}
			n = len(evs)
			for _, e := range evs {
				if err := s.dispatchOne(ctx, tx, e); err != nil {
					slog.Warn("outbox.dispatch gagal", "event_id", e.id, "event", e.kind, "error", err)
					if _, err := tx.Exec(ctx, `UPDATE outbox_events SET attempts = attempts + 1, last_error = $2
						WHERE id = $1`, e.id, truncate(err.Error(), 500)); err != nil {
						return err
					}
				}
			}
			return nil
		})
		if err != nil {
			return total, err
		}
		total += n
		if n < dispatchPage {
			return total, nil
		}
	}
}

func (s *Service) dispatchOne(ctx context.Context, tx pgx.Tx, e event) error {
	// Savepoint: kegagalan satu event tidak membatalkan event lain dalam halaman yang sama.
	sp, err := tx.Begin(ctx)
	if err != nil {
		return err
	}
	defer sp.Rollback(ctx) //nolint:errcheck // tidak berpengaruh setelah commit
	msg, err := s.render(ctx, sp, e)
	if err != nil {
		return err
	}
	if msg != nil {
		data, err := json.Marshal(map[string]any{"target": msg.target})
		if err != nil {
			return err
		}
		if _, err := sp.Exec(ctx, `INSERT INTO notifications (public_id, member_user_id, type, category, title, body,
			  data, outbox_event_id, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (outbox_event_id) DO NOTHING`, uuid.New(), msg.userID, msg.typ, msg.category, msg.title, msg.body,
			data, e.id, e.createdAt); err != nil {
			return err
		}
	}
	if _, err := sp.Exec(ctx, `UPDATE outbox_events SET published_at = $2, attempts = attempts + 1, last_error = NULL
		WHERE id = $1`, e.id, s.now()); err != nil {
		return err
	}
	return sp.Commit(ctx)
}

// render: teks per jenis (I6-4, panduan microcopy 03 §7). Angka dan nama dari data event atau baris terkait.
// nil = event bukan untuk member.
func (s *Service) render(ctx context.Context, q db.Q, e event) (*message, error) {
	str := func(k string) string {
		v, _ := e.payload[k].(string)
		return v
	}
	num := func(k string) int64 {
		switch v := e.payload[k].(type) {
		case float64:
			return int64(v)
		case string:
			n, _ := strconv.ParseInt(v, 10, 64)
			return n
		}
		return 0
	}
	idp := func(k string) *string {
		if v := str(k); v != "" {
			return &v
		}
		return nil
	}
	m := &message{}
	var err error
	switch e.aggType {
	case "redemption":
		var reward string
		err = q.QueryRow(ctx, `SELECT ms.member_user_id, COALESCE(r.reward_snapshot->>'name', '')
			FROM redemptions r JOIN memberships ms ON ms.id = r.membership_id WHERE r.id = $1`, e.aggID).
			Scan(&m.userID, &reward)
		if err != nil {
			return nil, err
		}
		m.category = CategoryRedemption
		m.target = &target{Screen: "REDEMPTION", ID: idp("redemption_id")}
		no := str("number")
		refund := ""
		if p := num("points_refunded"); p > 0 {
			refund = " " + fmtPts(p) + " poin dikembalikan ke saldo Anda."
		}
		switch e.kind {
		case "redemption.requested":
			m.typ, m.title, m.body = "REDEMPTION_REQUESTED", "Penukaran diajukan", reward+" · "+no+". Kami kabari setelah disetujui."
		case "redemption.approved":
			m.typ, m.title, m.body = "REDEMPTION_APPROVED", "Penukaran disetujui", reward+" · "+no+" segera diproses."
		case "redemption.processing":
			m.typ, m.title, m.body = "REDEMPTION_PROCESSING", "Penukaran sedang diproses", reward+" · "+no+" sedang disiapkan."
		case "redemption.shipped":
			body := "Penukaran " + no
			if t := str("tracking_number"); t != "" {
				body += " · Resi " + t
			}
			m.typ, m.title, m.body = "REDEMPTION_SHIPPED", reward+" sedang dikirim", body
		case "redemption.completed":
			m.typ, m.title, m.body = "REDEMPTION_COMPLETED", "Penukaran selesai", reward+" · "+no+" sudah selesai."
		case "redemption.rejected":
			body := "Penukaran " + no + " ditolak"
			if l := str("reason_label"); l != "" {
				body += ": " + l
			}
			m.typ, m.title, m.body = "REDEMPTION_REJECTED", "Penukaran ditolak", body+"."+refund
		case "redemption.cancelled":
			m.typ, m.title, m.body = "REDEMPTION_CANCELLED", "Penukaran dibatalkan", "Penukaran "+no+" dibatalkan."+refund
		default:
			return nil, nil
		}
	case "point_accrual":
		if e.kind != "points.available" && e.kind != "points.reduced" {
			return nil, nil
		}
		var uid *int64
		if err = q.QueryRow(ctx, `SELECT ms.member_user_id FROM point_accruals a
			LEFT JOIN memberships ms ON ms.id = a.membership_id WHERE a.id = $1`, e.aggID).Scan(&uid); err != nil {
			return nil, err
		}
		if uid == nil {
			return nil, nil
		}
		m.userID, m.category = *uid, CategoryPoints
		m.target = &target{Screen: "TRANSACTION", ID: idp("transaction_id")}
		if e.kind == "points.reduced" {
			// F-4: poin berkurang karena perubahan transaksi (mis. retur) atau dibatalkan seluruhnya.
			if num("points") == 0 {
				m.typ, m.title = "POINTS_CANCELLED", "Poin transaksi dibatalkan"
				m.body = "Poin dari " + str("do_number") + " (" + str("company") + ") dibatalkan karena transaksinya berubah, misalnya retur."
			} else {
				m.typ, m.title = "POINTS_REDUCED", "Poin transaksi berkurang"
				m.body = "Poin dari " + str("do_number") + " (" + str("company") + ") berubah dari " + fmtPts(num("points_before")) +
					" menjadi " + fmtPts(num("points")) + " karena transaksinya berubah, misalnya retur."
			}
			break
		}
		m.typ = "POINTS_AVAILABLE"
		m.title = fmtPts(num("points")) + " poin siap ditukar"
		m.body = "Poin dari " + str("do_number") + " (" + str("company") + ") sudah bisa ditukar."
	case "membership":
		if e.kind != "points.expiring" && e.kind != "points.adjusted" {
			return nil, nil
		}
		if err = q.QueryRow(ctx, `SELECT member_user_id FROM memberships WHERE id = $1`, e.aggID).Scan(&m.userID); err != nil {
			return nil, err
		}
		if e.kind == "points.adjusted" {
			// F-4: adjustment poin DO yang disetujui admin.
			m.category, m.typ = CategoryPoints, "POINTS_ADJUSTED"
			m.target = &target{Screen: "POINTS"}
			if id := idp("transaction_id"); id != nil {
				m.target = &target{Screen: "TRANSACTION", ID: id}
			}
			p := num("points")
			if p > 0 {
				m.title = fmtPts(p) + " poin ditambahkan"
			} else {
				m.title = fmtPts(-p) + " poin dikurangi"
			}
			m.body = "Penyesuaian poin untuk " + str("do_number") + " (" + str("company") + ") oleh admin."
			break
		}
		m.category, m.typ = CategoryPoints, "POINTS_EXPIRING"
		m.target = &target{Screen: "POINTS"}
		m.title = fmtPts(num("points")) + " poin akan kedaluwarsa"
		m.body = "Poin ini hangus dalam " + strconv.FormatInt(num("days_left"), 10) + " hari. Tukar sebelum kedaluwarsa."
	case "customer_mapping":
		if err = q.QueryRow(ctx, `SELECT ms.member_user_id FROM membership_customer_mappings m
			JOIN memberships ms ON ms.id = m.membership_id WHERE m.id = $1`, e.aggID).Scan(&m.userID); err != nil {
			return nil, err
		}
		m.category = CategoryPoints
		m.target = &target{Screen: "CUSTOMER_LINK", ID: idp("mapping_id")}
		co := str("company")
		switch e.kind {
		case "customer_link.linked":
			m.typ, m.title = "CUSTOMER_LINK_LINKED", "Akun pelanggan terhubung"
			m.body = "Akun pelanggan di " + co + " sudah terhubung. Pembelian dari akun ini menjadi poin."
		case "customer_link.rejected":
			m.typ, m.title = "CUSTOMER_LINK_REJECTED", "Akun pelanggan belum bisa dihubungkan"
			m.body = "Pengajuan akun pelanggan di " + co + " ditolak. Lihat alasannya di Profil."
		case "customer_link.document_requested":
			m.typ, m.title = "CUSTOMER_LINK_DOCUMENT_REQUESTED", "Dokumen tambahan diminta"
			m.body = "Admin meminta dokumen untuk akun pelanggan di " + co + ". Kirim sebelum batas waktu."
		case "customer_link.unlinked":
			m.typ, m.title = "CUSTOMER_LINK_UNLINKED", "Akun pelanggan dilepas"
			m.body = "Akun pelanggan di " + co + " tidak lagi terhubung. Pembelian baru dari akun ini tidak menjadi poin."
		default:
			return nil, nil
		}
	default:
		return nil, nil
	}
	return m, nil
}

// ---- push ----

type pending struct {
	id       int64
	pub      uuid.UUID
	userID   int64
	title    string
	body     string
	category string
	screen   *string
	target   *string
}

// SendPending mengirim push untuk notifikasi baru yang belum dikirim. Push dilewati (SKIPPED) bila jenisnya
// dimatikan member (RN-1) atau tidak ada perangkat aktif. Gagal = FAILED tanpa ulang (kotak tetap menyimpan kabar).
func (s *Service) SendPending(ctx context.Context) (int, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, public_id, member_user_id, title, body, category,
		  data->'target'->>'screen', data->'target'->>'id'
		FROM notifications WHERE push_status = 'NOT_SENT' AND created_at > $1 ORDER BY id LIMIT $2`,
		s.now().Add(-pushWindow), dispatchPage)
	if err != nil {
		return 0, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (pending, error) {
		var p pending
		return p, r.Scan(&p.id, &p.pub, &p.userID, &p.title, &p.body, &p.category, &p.screen, &p.target)
	})
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, p := range list {
		status, err := s.sendOne(ctx, p)
		if err != nil {
			return sent, err
		}
		var at *time.Time
		if status == "SENT" {
			sent++
			at = ptr(s.now())
		}
		if _, err := s.pool.Exec(ctx, `UPDATE notifications SET push_status = $2, push_sent_at = $3 WHERE id = $1`,
			p.id, status, at); err != nil {
			return sent, err
		}
	}
	// Notifikasi yang lewat jendela tanpa sempat dikirim tidak lagi di-push.
	if _, err := s.pool.Exec(ctx, `UPDATE notifications SET push_status = 'SKIPPED'
		WHERE push_status = 'NOT_SENT' AND created_at <= $1`, s.now().Add(-pushWindow)); err != nil {
		return sent, err
	}
	return sent, nil
}

func (s *Service) sendOne(ctx context.Context, p pending) (string, error) {
	pr, err := loadPrefs(ctx, s.pool, p.userID)
	if err != nil {
		return "", err
	}
	if !pr.allows(p.category) {
		return "SKIPPED", nil
	}
	// Perangkat aktif: token ada, perangkat tidak dicabut, dan masih punya sesi yang berlaku (keluar = tidak di-push).
	rows, err := s.pool.Query(ctx, `SELECT d.id, d.fcm_token FROM member_devices d
		WHERE d.member_user_id = $1 AND d.fcm_token IS NOT NULL AND d.revoked_at IS NULL
		  AND EXISTS (SELECT 1 FROM member_sessions x WHERE x.member_device_id = d.id AND x.revoked_at IS NULL
		    AND x.expires_at > $2)`, p.userID, s.now())
	if err != nil {
		return "", err
	}
	type dev struct {
		id    int64
		token string
	}
	devs, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (dev, error) {
		var d dev
		return d, r.Scan(&d.id, &d.token)
	})
	if err != nil {
		return "", err
	}
	if len(devs) == 0 {
		return "SKIPPED", nil
	}
	data := map[string]string{"notification_id": p.pub.String()}
	if p.screen != nil {
		data["screen"] = *p.screen
	}
	if p.target != nil {
		data["id"] = *p.target
	}
	ok := false
	for _, d := range devs {
		err := s.push.Send(ctx, Push{Token: d.token, Title: p.title, Body: p.body, Data: data})
		switch {
		case err == nil:
			ok = true
		case errors.Is(err, ErrTokenInvalid):
			// Token tidak berlaku lagi (aplikasi dihapus/token diganti): hapus agar tidak dicoba lagi.
			if _, err := s.pool.Exec(ctx, `UPDATE member_devices SET fcm_token = NULL WHERE id = $1 AND fcm_token = $2`,
				d.id, d.token); err != nil {
				return "", err
			}
		default:
			slog.Warn("push gagal", "notification_id", p.pub, "error", err)
		}
	}
	if ok {
		return "SENT", nil
	}
	return "FAILED", nil
}

// ---- pengingat poin kedaluwarsa ----

// QueueExpiryReminders: satu event per member per tanggal kedaluwarsa dalam jendela points.expiry_reminder_days.
// Tanpa pengaturan itu tidak ada pengingat (angka tidak ditulis di kode).
func (s *Service) QueueExpiryReminders(ctx context.Context) (int64, error) {
	var raw []byte
	err := s.pool.QueryRow(ctx, `SELECT value FROM system_settings WHERE key = 'points.expiry_reminder_days'`).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	var days *int64
	if err := json.Unmarshal(raw, &days); err != nil || days == nil || *days < 1 {
		return 0, nil //nolint:nilerr // nilai kosong/tidak sah = pengingat tidak aktif
	}
	now := s.now()
	tag, err := s.pool.Exec(ctx, `INSERT INTO outbox_events (event_type, aggregate_type, aggregate_id, payload, created_at)
		SELECT 'points.expiring', 'membership', l.membership_id,
		  jsonb_build_object('points', sum(l.remaining_points), 'expires_at', l.expires_at,
		    'days_left', GREATEST(1, ceil(extract(epoch FROM (l.expires_at - $1)) / 86400))::int), $1
		FROM point_lots l
		WHERE l.point_type = 'REWARD' AND l.remaining_points > 0
		  AND l.expires_at > $1 AND l.expires_at <= $1 + make_interval(days => $2::int)
		  AND NOT EXISTS (SELECT 1 FROM outbox_events o WHERE o.event_type = 'points.expiring'
		    AND o.aggregate_type = 'membership' AND o.aggregate_id = l.membership_id
		    AND (o.payload->>'expires_at')::timestamptz = l.expires_at)
		GROUP BY l.membership_id, l.expires_at`, now, *days)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// ---- format ----

// fmtPts: pemisah ribuan titik (format Indonesia), sama dengan aplikasi.
func fmtPts(n int64) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	if neg {
		return "−" + b.String()
	}
	return b.String()
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func ptr[T any](v T) *T { return &v }
