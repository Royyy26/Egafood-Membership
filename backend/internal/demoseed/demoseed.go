// Package demoseed mengisi database kosong dengan data demo untuk staging/presentasi (dokumen 49 P-1).
//
// Prinsip: data Accurate masuk lewat sinkron asli dari data contoh (ACCURATE_MODE=fixture), poin dihitung mesin
// poin asli, dan penukaran dibuat lewat API asli (login member → tukar → langkah admin). Hanya data master contoh
// (pengaturan, program, katalog, member, mapping) yang ditulis langsung. Kata sandi demo dibuat acak dan ditulis
// sekali ke file di server, tidak pernah ke log atau repo.
package demoseed

import (
	"bytes"
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"egafood-membership/backend/internal/integration"
	"egafood-membership/backend/internal/integration/accurate"
	"egafood-membership/backend/internal/members"
	"egafood-membership/backend/internal/platform/blob"
	"egafood-membership/backend/internal/platform/crypto"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/points"
)

//go:embed assets/*.webp
var assets embed.FS

// Deps: modul asli yang dipakai seed. API = router lengkap (/api/v1), dipanggil di dalam proses.
type Deps struct {
	Pool        *pgxpool.Pool
	Integ       *integration.Service
	Points      *points.Service
	API         http.Handler
	Blob        *blob.Disk // nil: reward dan promosi tanpa gambar
	EmailDomain string     // domain email admin demo
	OutFile     string     // file akun demo; tidak boleh sudah ada
	Log         io.Writer
}

// ErrNotEmpty: database sudah berisi member atau akun Accurate; seed tidak dijalankan ulang.
var ErrNotEmpty = errors.New("database sudah berisi data member atau akun Accurate; seed-demo dilewati")

type seeder struct {
	Deps
	adminID  int64
	adminLog [2]string // email dan kata sandi Super Admin demo, untuk login API di langkah penukaran
	adminTok string
	memberPw string
	accounts strings.Builder
	now      time.Time
}

func (s *seeder) logf(format string, a ...any) { fmt.Fprintf(s.Log, format+"\n", a...) }

// Run menjalankan seluruh seed. Aman diulang: database yang sudah berisi data dilewati (ErrNotEmpty).
func Run(ctx context.Context, d Deps) error {
	s := &seeder{Deps: d, now: time.Now()}
	var n int
	if err := s.Pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM member_users) + (SELECT count(*) FROM accurate_accounts)`).
		Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return ErrNotEmpty
	}
	var roles int
	if err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM roles WHERE code IN ('SUPER_ADMIN', 'ADMIN')`).Scan(&roles); err != nil {
		return err
	}
	if roles < 2 {
		return errors.New("role SUPER_ADMIN/ADMIN belum ada: jalankan `membership provision` dulu")
	}
	// File akun dibuat lebih dulu (eksklusif) agar kata sandi tidak hilang bila seed gagal di tengah.
	f, err := os.OpenFile(s.OutFile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("file akun demo: %w", err)
	}
	defer f.Close()

	steps := []struct {
		name string
		fn   func(context.Context) error
	}{
		{"pengaturan dan kode alasan", s.config},
		{"admin demo", s.admins},
		{"koneksi Accurate data contoh", s.accurate},
		{"program dan aturan poin", s.program},
		{"sinkron customer, barang, faktur", s.sync},
		{"produk program", s.eligible},
		{"member dan akun pelanggan", s.members},
		{"hitung poin", s.evaluate},
		{"katalog reward", s.rewards},
		{"info dan promosi", s.promotions},
		{"penukaran", s.redemptions},
	}
	for _, st := range steps {
		s.logf("• %s", st.name)
		if err := st.fn(ctx); err != nil {
			_, _ = f.WriteString(s.accounts.String())
			return fmt.Errorf("%s: %w", st.name, err)
		}
	}
	if _, err := f.WriteString(s.accounts.String()); err != nil {
		return err
	}
	return s.summary(ctx)
}

// ---- pengaturan ----

func (s *seeder) config(ctx context.Context) error {
	return db.InTx(ctx, s.Pool, func(tx pgx.Tx) error {
		for k, v := range settings {
			if _, err := tx.Exec(ctx, `INSERT INTO system_settings (key, value) VALUES ($1, $2::jsonb)
				ON CONFLICT (key) DO NOTHING`, k, v); err != nil {
				return err
			}
		}
		for _, r := range reasons {
			if _, err := tx.Exec(ctx, `INSERT INTO reason_codes (context, code, label, requires_note, sort_order)
				SELECT $1, $2, $3, $4, $5 WHERE NOT EXISTS (SELECT 1 FROM reason_codes WHERE context = $1 AND code = $2)`,
				r.context, r.code, r.label, r.note, r.sort); err != nil {
				return err
			}
		}
		return nil
	})
}

// ---- admin ----

func (s *seeder) admins(ctx context.Context) error {
	s.accounts.WriteString("AKUN DEMO STAGING — dibuat " + s.now.Format("2006-01-02 15:04 MST") + "\n")
	s.accounts.WriteString("Simpan di pengelola kata sandi lalu hapus file ini dari server.\n\nADMIN (web admin)\n")
	type adm struct{ local, name, role string }
	list := []adm{{"superadmin", "Super Admin Demo", "SUPER_ADMIN"}, {"admin", "Admin Operasional Demo", "ADMIN"}}
	return db.InTx(ctx, s.Pool, func(tx pgx.Tx) error {
		for i, a := range list {
			pw, err := password()
			if err != nil {
				return err
			}
			hash, err := crypto.HashPassword(pw)
			if err != nil {
				return err
			}
			email := a.local + "@" + s.EmailDomain
			var id int64
			if err := tx.QueryRow(ctx, `INSERT INTO admin_users (public_id, email, name, password_hash, all_databases)
				VALUES ($1, $2, $3, $4, true) RETURNING id`, uuid.New(), email, a.name, hash).Scan(&id); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO admin_user_roles (admin_user_id, role_id) SELECT $1, id FROM roles WHERE code = $2`,
				id, a.role); err != nil {
				return err
			}
			if i == 0 {
				s.adminID, s.adminLog = id, [2]string{email, pw}
			}
			fmt.Fprintf(&s.accounts, "  %-24s %s  (%s)\n", email, pw, a.role)
		}
		return nil
	})
}

// ---- Accurate ----

func (s *seeder) accurate(ctx context.Context) error {
	if _, err := s.Integ.ConnectFixture(ctx, s.adminID); err != nil {
		return err
	}
	// Aktivasi langsung (di lingkungan nyata lewat approval A-02): sinkron dan perhitungan poin berjalan.
	tag, err := s.Pool.Exec(ctx, `UPDATE accurate_databases SET integration_status = 'ACTIVE', point_processing_status = 'RUNNING',
		sync_interval_minutes = 60, backfill_from_date = $1::date, activated_at = $2, activated_by_admin_id = $3
		WHERE discovery_status = 'DISCOVERED'`, programStart, s.now, s.adminID)
	if err != nil {
		return err
	}
	s.logf("  %d database Accurate aktif", tag.RowsAffected())
	return nil
}

func (s *seeder) dbIDs(ctx context.Context) ([]int64, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id FROM accurate_databases WHERE integration_status = 'ACTIVE' ORDER BY id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

func (s *seeder) program(ctx context.Context) error {
	return db.InTx(ctx, s.Pool, func(tx pgx.Tx) error {
		var id int64
		if err := tx.QueryRow(ctx, `INSERT INTO loyalty_programs (public_id, code, name, status, effective_from, claim_window_days,
			activation_basis, value_source, expiry_policy, redemption_hold_days, created_by_admin_id)
			VALUES ($1, 'TABUNGAN_DEMO', 'Program Tabungan Poin (demo)', 'ACTIVE', $2::date, 90, 'INVOICE_ISSUED', 'SALES_INVOICE',
			  'NONE', 0, $3) RETURNING id`, uuid.New(), programStart, s.adminID).Scan(&id); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO point_rule_versions (program_id, membership_category, effective_from, created_by_admin_id,
			version_no, rupiah_per_point, change_reason) VALUES ($1, NULL, $2::date, $3, 1, 5000000, 'Data demo')`,
			id, programStart, s.adminID)
		return err
	})
}

func (s *seeder) sync(ctx context.Context) error {
	ids, err := s.dbIDs(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		for _, e := range []accurate.Entity{accurate.Customer, accurate.Item, accurate.SalesInvoice} {
			if err := s.Integ.SyncEntity(ctx, id, e, "MANUAL", &s.adminID); err != nil {
				return fmt.Errorf("database %d %s: %w", id, e, err)
			}
		}
	}
	var c, i, d int
	err = s.Pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM accurate_customers), (SELECT count(*) FROM accurate_items),
		(SELECT count(*) FROM delivery_orders)`).Scan(&c, &i, &d)
	s.logf("  %d customer, %d barang, %d faktur", c, i, d)
	return err
}

func (s *seeder) eligible(ctx context.Context) error {
	_, err := s.Pool.Exec(ctx, `INSERT INTO eligible_products (program_id, accurate_database_id, accurate_item_id, effective_from,
		created_by_admin_id)
		SELECT p.id, i.accurate_database_id, i.accurate_item_id, $2::date, $3 FROM accurate_items i
		CROSS JOIN loyalty_programs p WHERE p.code = 'TABUNGAN_DEMO' AND i.item_no = ANY($1)`, eligibleItems, programStart, s.adminID)
	return err
}

// ---- member ----

func day(d string, hour int) time.Time {
	t, _ := time.ParseInLocation("2006-01-02", d, time.FixedZone("WIB", 7*3600))
	return t.Add(time.Duration(hour) * time.Hour)
}

func (s *seeder) members(ctx context.Context) error {
	pw, err := password()
	if err != nil {
		return err
	}
	s.memberPw = pw
	hash, err := crypto.HashPassword(pw)
	if err != nil {
		return err
	}
	fmt.Fprintf(&s.accounts, "\nMEMBER (aplikasi; masuk dengan nomor HP + kata sandi)\n  kata sandi semua member demo: %s\n", pw)
	return db.InTx(ctx, s.Pool, func(tx pgx.Tx) error {
		var format string
		if err := tx.QueryRow(ctx, `SELECT value #>> '{}' FROM system_settings WHERE key = 'membership.number_format'`).
			Scan(&format); err != nil {
			return err
		}
		var rejectID int64
		if err := tx.QueryRow(ctx, `SELECT id FROM reason_codes WHERE context = 'MAPPING_REJECTION' AND code = 'BUKTI_KURANG'`).
			Scan(&rejectID); err != nil {
			return err
		}
		for _, m := range demoMembers {
			type cust struct {
				db, id    int64
				no, phone string
				address   *string
			}
			var cs []cust
			for _, no := range m.customers {
				var c cust
				if err := tx.QueryRow(ctx, `SELECT accurate_database_id, accurate_customer_id, customer_no, mobile_phone_e164, address
					FROM accurate_customers WHERE customer_no = $1`, no).Scan(&c.db, &c.id, &c.no, &c.phone, &c.address); err != nil {
					return fmt.Errorf("customer %s: %w", no, err)
				}
				cs = append(cs, c)
			}
			phone := m.phone
			var address *string
			if len(cs) > 0 {
				phone, address = cs[0].phone, cs[0].address
			}
			// Pengajuan ditolak tanpa pengajuan lain: akun kembali Terdaftar (dokumen 49 AU-2).
			status := map[string]string{"LINKED": "VERIFIED", "": "REGISTERED", "REJECTED": "REGISTERED"}[m.status]
			if status == "" {
				status = "PENDING_VERIFICATION"
			}
			joined := day(m.joined, 9)
			var userID, msID int64
			if err := tx.QueryRow(ctx, `INSERT INTO member_users (public_id, name, phone_e164, account_status, consent_tnc_version,
				consent_privacy_version, consent_at, password_hash, password_set_at, created_at)
				VALUES ($1, $2, $3, $4, 'v1', 'v1', $5, $6, $5, $5) RETURNING id`,
				uuid.New(), m.name, phone, status, joined, hash).Scan(&userID); err != nil {
				return fmt.Errorf("member %s: %w", m.name, err)
			}
			num, err := members.FormatNumber(ctx, tx, format, "membership_number_seq", "membership.number_format")
			if err != nil {
				return err
			}
			source := "SELF_DECLARED"
			var verified *time.Time
			var verifier *int64
			if m.status == "LINKED" {
				v := joined.Add(26 * time.Hour)
				source, verified, verifier = "ADMIN", &v, &s.adminID
			}
			company := &m.company
			if m.company == "" {
				company = nil
			}
			if err := tx.QueryRow(ctx, `INSERT INTO memberships (public_id, member_user_id, membership_number, category, category_source,
				company_name, pic_name, address, joined_at, verified_at, verified_by_admin_id)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING id`, uuid.New(), userID, num, m.category, source,
				company, m.name, address, joined, verified, verifier).Scan(&msID); err != nil {
				return err
			}
			for _, c := range cs {
				submitted := joined.Add(time.Hour)
				var linked, decided, reqAt, dueAt *time.Time
				var reason *int64
				var note, reqNote *string
				switch m.status {
				case "LINKED":
					linked, decided = verified, verified
				case "WAITING_MEMBER_DOCUMENT":
					r, d := s.now.Add(-24*time.Hour), s.now.Add(6*24*time.Hour)
					n := "Mohon kirim foto faktur atau nota pembelian terakhir atas nama toko."
					reqAt, dueAt, reqNote = &r, &d, &n
				case "REJECTED":
					d := submitted.Add(30 * time.Hour)
					n := "Foto bukti tidak menunjukkan nama toko."
					decided, reason, note = &d, &rejectID, &n
				}
				var verBy *int64
				if decided != nil {
					verBy = &s.adminID
				}
				var mapID int64
				if err := tx.QueryRow(ctx, `INSERT INTO membership_customer_mappings (public_id, membership_id, accurate_database_id,
					accurate_customer_id, customer_no_snapshot, status, match_method, submitted_at, linked_at, verified_at,
					verified_by_admin_id, document_requested_at, document_due_at, document_request_note, rejected_reason_code_id,
					rejected_note)
					VALUES ($1, $2, $3, $4, $5, $6, 'AUTO_PHONE', $7, $8, $9, $10, $11, $12, $13, $14, $15) RETURNING id`,
					uuid.New(), msID, c.db, c.id, c.no, m.status, submitted, linked, decided, verBy, reqAt, dueAt, reqNote,
					reason, note).Scan(&mapID); err != nil {
					return fmt.Errorf("akun pelanggan %s: %w", c.no, err)
				}
				if _, err := tx.Exec(ctx, `INSERT INTO mapping_history (mapping_id, from_status, to_status, actor_type, actor_id, note,
					created_at) VALUES ($1, NULL, 'PENDING_VERIFICATION', 'MEMBER', $2, NULL, $3)`, mapID, userID, submitted); err != nil {
					return err
				}
				if m.status != "PENDING_VERIFICATION" {
					at := submitted.Add(time.Hour)
					if decided != nil {
						at = *decided
					} else if reqAt != nil {
						at = *reqAt
					}
					if _, err := tx.Exec(ctx, `INSERT INTO mapping_history (mapping_id, from_status, to_status, actor_type, actor_id,
						note, created_at) VALUES ($1, 'PENDING_VERIFICATION', $2, 'ADMIN', $3, $4, $5)`,
						mapID, m.status, s.adminID, firstNonNil(note, reqNote), at); err != nil {
						return err
					}
				}
			}
			label := map[string]string{"LINKED": "terhubung", "PENDING_VERIFICATION": "menunggu verifikasi",
				"WAITING_MEMBER_DOCUMENT": "diminta dokumen", "REJECTED": "ditolak", "": "belum menghubungkan"}[m.status]
			fmt.Fprintf(&s.accounts, "  %-16s %-18s %-11s %s\n", phone, m.name, m.category, label)
		}
		return nil
	})
}

func firstNonNil(a, b *string) *string {
	if a != nil {
		return a
	}
	return b
}

func (s *seeder) evaluate(ctx context.Context) error {
	rows, err := s.Pool.Query(ctx, `SELECT id FROM delivery_orders ORDER BY trans_date, id`)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	out := map[string]int{}
	for _, id := range ids {
		r, err := s.Points.Evaluate(ctx, id)
		if err != nil {
			return fmt.Errorf("faktur %d: %w", id, err)
		}
		out[string(r.Outcome)]++
	}
	s.logf("  hasil evaluasi: %v", out)
	return nil
}

// ---- katalog dan promosi ----

func (s *seeder) image(prefix, name string) (*string, error) {
	if s.Blob == nil {
		return nil, nil
	}
	data, err := assets.ReadFile("assets/" + name + ".webp")
	if err != nil {
		return nil, err
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	key := prefix + hex.EncodeToString(b)
	if err := s.Blob.Write(key, data); err != nil {
		return nil, err
	}
	return &key, nil
}

func (s *seeder) rewards(ctx context.Context) error {
	return db.InTx(ctx, s.Pool, func(tx pgx.Tx) error {
		cat := map[string]int64{}
		for i, name := range rewardCategories {
			var id int64
			if err := tx.QueryRow(ctx, `INSERT INTO reward_categories (public_id, name, sort_order) VALUES ($1, $2, $3) RETURNING id`,
				uuid.New(), name, (i+1)*10).Scan(&id); err != nil {
				return err
			}
			cat[name] = id
		}
		for _, r := range demoRewards {
			img, err := s.image("reward/", r.image)
			if err != nil {
				return err
			}
			targets := r.targets
			if targets == nil {
				targets = []string{}
			}
			var terms *string
			if r.terms != "" {
				terms = &r.terms
			}
			var id int64
			if err := tx.QueryRow(ctx, `INSERT INTO rewards (public_id, category_id, name, description, terms, image_object_key,
				required_points, stock, status, target_categories) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`,
				uuid.New(), cat[r.category], r.name, r.desc, terms, img, r.points, r.stock, r.status, targets).Scan(&id); err != nil {
				return fmt.Errorf("reward %s: %w", r.name, err)
			}
		}
		return nil
	})
}

func (s *seeder) promotions(ctx context.Context) error {
	return db.InTx(ctx, s.Pool, func(tx pgx.Tx) error {
		for i, p := range demoPromos {
			img, err := s.image("promotion/", p.image)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO promotions (public_id, kind, title, body, image_object_key, sort_order, status,
				created_by_admin_id) VALUES ($1, $2, $3, $4, $5, $6, 'ACTIVE', $7)`,
				uuid.New(), p.kind, p.title, p.body, img, i+1, s.adminID); err != nil {
				return err
			}
		}
		return nil
	})
}

// ---- penukaran lewat API asli ----

type apiResp struct {
	status int
	body   map[string]any
}

func (r apiResp) data() map[string]any { m, _ := r.body["data"].(map[string]any); return m }

func (s *seeder) call(method, path, token string, body any, hdr ...string) (apiResp, error) {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return apiResp{}, err
		}
	}
	req := httptest.NewRequest(method, "/api/v1"+path, &buf)
	req.RemoteAddr = "127.0.0.1:1"
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	rec := httptest.NewRecorder()
	s.API.ServeHTTP(rec, req)
	out := apiResp{status: rec.Code}
	_ = json.Unmarshal(rec.Body.Bytes(), &out.body)
	return out, nil
}

// errOf: ringkasan galat API tanpa isi permintaan (yang bisa memuat kata sandi).
func errOf(what string, r apiResp) error {
	e, _ := r.body["error"].(map[string]any)
	return fmt.Errorf("%s: HTTP %d %v", what, r.status, e["code"])
}

func (s *seeder) redemptions(ctx context.Context) error {
	var email, pw string
	for _, ln := range strings.Split(s.accounts.String(), "\n") {
		if f := strings.Fields(ln); len(f) >= 3 && f[2] == "(SUPER_ADMIN)" {
			email, pw = f[0], f[1]
		}
	}
	r, err := s.call("POST", "/admin/auth/login", "", map[string]string{"email": email, "password": pw})
	if err != nil {
		return err
	}
	if r.status != 200 {
		return errOf("login admin", r)
	}
	s.adminTok, _ = r.data()["access_token"].(string)

	rewardIDs := map[string]struct {
		id  string
		pts int64
	}{}
	rows, err := s.Pool.Query(ctx, `SELECT name, public_id::text, required_points FROM rewards`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var n, id string
		var p int64
		if err := rows.Scan(&n, &id, &p); err != nil {
			return err
		}
		rewardIDs[n] = struct {
			id  string
			pts int64
		}{id, p}
	}
	rows.Close()

	tokens := map[int]string{}
	for i, x := range demoRedemptions {
		m := demoMembers[x.member]
		tok, ok := tokens[x.member]
		if !ok {
			var phone string
			if err := s.Pool.QueryRow(ctx, `SELECT u.phone_e164 FROM member_users u WHERE u.name = $1`, m.name).Scan(&phone); err != nil {
				return err
			}
			r, err := s.call("POST", "/auth/login", "", map[string]any{"phone_e164": phone, "password": s.memberPw,
				"device": map[string]string{"device_id": fmt.Sprintf("seed-demo-perangkat-%02d", x.member), "platform": "ANDROID"}})
			if err != nil {
				return err
			}
			if r.status != 200 {
				return errOf("login member "+m.name, r)
			}
			tok, _ = r.data()["access_token"].(string)
			tokens[x.member] = tok
		}
		rw := rewardIDs[x.reward]
		r, err := s.call("POST", "/rewards/redeem", tok, map[string]any{"reward_id": rw.id, "expected_points": rw.pts},
			"Idempotency-Key", fmt.Sprintf("seed-demo-penukaran-%03d", i))
		if err != nil {
			return err
		}
		if r.status != 201 {
			s.logf("  lewati %s → %s: %v", m.name, x.reward, errOf("tukar", r))
			continue
		}
		id, _ := r.data()["id"].(string)
		steps := map[string][]string{
			"REQUESTED":  nil,
			"APPROVED":   {"approve"},
			"PROCESSING": {"approve", "process"},
			"SHIPPED":    {"approve", "process", "ship"},
			"COMPLETED":  {"approve", "process", "ship", "complete"},
			"REJECTED":   {"reject"},
		}[x.final]
		for _, st := range steps {
			var body any = map[string]any{}
			switch st {
			case "ship":
				body = map[string]string{"courier": "JNE", "tracking_number": fmt.Sprintf("DEMO%08d", i+1)}
			case "reject":
				body = map[string]any{"reason_code": "STOK_GUDANG_KOSONG", "restock": true}
			}
			r, err := s.call("POST", "/admin/redemptions/"+id+"/"+st, s.adminTok, body)
			if err != nil {
				return err
			}
			if r.status != 200 {
				return errOf("penukaran "+st, r)
			}
		}
	}
	return nil
}

// ---- ringkasan ----

func (s *seeder) summary(ctx context.Context) error {
	var nMembers, linked, pending, unclaimed, nRedemptions int
	var avail int64
	err := s.Pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM member_users),
		(SELECT count(*) FROM membership_customer_mappings WHERE status = 'LINKED'),
		(SELECT count(*) FROM membership_customer_mappings WHERE status IN ('PENDING_VERIFICATION','WAITING_MEMBER_DOCUMENT')),
		(SELECT count(*) FROM delivery_orders d WHERE NOT EXISTS (SELECT 1 FROM membership_customer_mappings m
		   WHERE m.accurate_database_id = d.accurate_database_id AND m.accurate_customer_id = d.accurate_customer_id
		   AND m.status = 'LINKED')),
		(SELECT count(*) FROM redemptions),
		(SELECT coalesce(sum(available), 0) FROM point_balances)`).Scan(&nMembers, &linked, &pending, &unclaimed, &nRedemptions, &avail)
	if err != nil {
		return err
	}
	s.logf("selesai: %d member, %d akun terhubung, %d menunggu verifikasi, %d faktur belum diklaim, %d penukaran, %d poin siap ditukar",
		nMembers, linked, pending, unclaimed, nRedemptions, avail)
	s.logf("akun demo ditulis ke %s (izin 0600). Simpan lalu hapus file itu.", s.OutFile)
	return nil
}

// password: 20 karakter acak tanpa huruf yang mirip (memenuhi minimal 12 admin dan 8 member).
func password() (string, error) {
	const alphabet = "abcdefghjkmnpqrstuvwxyzABCDEFGHJKMNPQRSTUVWXYZ23456789"
	var b strings.Builder
	for i := 0; i < 20; i++ {
		if i > 0 && i%5 == 0 {
			b.WriteByte('-')
		}
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		b.WriteByte(alphabet[n.Int64()])
	}
	return b.String(), nil
}
