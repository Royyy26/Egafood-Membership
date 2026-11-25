package transactions

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/catalog"
	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/platform/jobs"
	"egafood-membership/backend/internal/points"
)

// Uji endpoint layar Transaksi. Butuh database yang sudah `migrate up`, dihubungi sebagai role aplikasi:
//   TEST_DATABASE_URL=postgres://membership_app@localhost:55432/egafood_go?sslmode=disable
// Setiap uji membuat database Accurate, program (rentang tanggal unik), member, dan DO sendiri.

func TestMain(m *testing.M) {
	if url := os.Getenv("TEST_DATABASE_URL"); url != "" {
		if err := provision(url); err != nil {
			fmt.Fprintln(os.Stderr, "provisioning uji gagal:", err)
			os.Exit(1)
		}
	}
	os.Exit(m.Run())
}

func testConfig() *config.Config {
	return &config.Config{Env: config.EnvTest, JWTSigningKey: bytes.Repeat([]byte{3}, 32),
		DataEncryptionKey: bytes.Repeat([]byte{5}, 32), AdminWebBaseURL: "http://admin.uji.local", TOTPIssuer: "Membership Uji",
		AccurateMode: "fixture", AdminAccessTTL: 10 * time.Minute, AdminRefreshTTL: 12 * time.Hour,
		AdminChallengeTTL: 5 * time.Minute, AdminInvitationTTL: 72 * time.Hour, AdminLoginMaxFailure: 5,
		AdminLockDuration: 15 * time.Minute, AuthRateLimitPerMin: 100000}
}

func provision(url string) error {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()
	cat, err := catalog.Load()
	if err != nil {
		return err
	}
	adm, err := admin.New(pool, testConfig(), cat)
	if err != nil {
		return err
	}
	_, err = adm.Provision(ctx, "pertama-"+uuid.NewString()[:8]+"@uji.local", "Super Admin Uji")
	return err
}

// fakeSync menggantikan paket integration (sinkron per DO diuji di sana).
type fakeSync struct {
	blocked string
	queued  []int64
}

func (f *fakeSync) DOSyncBlocked(context.Context, db.Q, int64) (string, error) { return f.blocked, nil }
func (f *fakeSync) QueueDOSync(_ context.Context, _ pgx.Tx, doID, _ int64) (bool, error) {
	for _, id := range f.queued {
		if id == doID {
			return false, nil
		}
	}
	f.queued = append(f.queued, doID)
	return true, nil
}

type env struct {
	t       *testing.T
	ctx     context.Context
	pool    *pgxpool.Pool
	cfg     *config.Config
	adm     *admin.Service
	pts     *points.Service
	s       *Service
	sync    *fakeSync
	srv     *httptest.Server
	adminID int64
	base    time.Time
	progID  int64
	items   map[string]int64
	members map[string]int64
	dos     map[string]int64
	dbs     map[string]int64
}

func newEnv(t *testing.T) *env {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi; uji integrasi dilewati")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg := testConfig()
	adm, err := admin.New(pool, cfg, cat)
	if err != nil {
		t.Fatal(err)
	}
	if err := adm.SyncPermissions(ctx); err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, ctx: ctx, pool: pool, cfg: cfg, adm: adm, pts: points.New(pool), sync: &fakeSync{},
		items: map[string]int64{}, members: map[string]int64{}, dos: map[string]int64{}, dbs: map[string]int64{}}
	workers := river.NewWorkers()
	if err := e.pts.Workers(workers); err != nil {
		t.Fatal(err)
	}
	jc, err := jobs.NewInsertOnly(pool, workers)
	if err != nil {
		t.Fatal(err)
	}
	e.pts.SetJobs(jc)
	if e.s, err = New(pool, adm, e.pts, e.sync, cfg, "sales_returns"); err != nil {
		t.Fatal(err)
	}
	e.must(pool.QueryRow(ctx, `SELECT id FROM admin_users ORDER BY id LIMIT 1`).Scan(&e.adminID))
	e.base = time.Date(3000, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, int(rand.Int64N(300_000))*3)
	r := chi.NewRouter()
	r.Use(httpx.RequestContext(false), httpx.Recover)
	r.Route("/api/v1", func(r chi.Router) { adm.Mount(r); e.s.Mount(r) })
	e.srv = httptest.NewServer(r)
	t.Cleanup(e.srv.Close)
	return e
}

func (e *env) must(err error) {
	e.t.Helper()
	if err != nil {
		e.t.Fatal(err)
	}
}

func uniq(prefix string) string { return prefix + strings.ReplaceAll(uuid.NewString()[:8], "-", "") }

// database membuat database Accurate aktif dengan poin berjalan.
func (e *env) database(alias string) int64 {
	e.t.Helper()
	var acct, id int64
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO accurate_accounts (public_id, auth_type, accurate_user_id, connection_status)
		VALUES ($1, 'OAUTH', $2, 'DISCONNECTED') RETURNING id`, uuid.New(), "uji-trx-"+uuid.NewString()).Scan(&acct))
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO accurate_databases (public_id, accurate_account_id, accurate_db_id, alias,
		  integration_status, sync_interval_minutes, point_processing_status)
		VALUES ($1, $2, $3, $4, 'ACTIVE', 60, 'RUNNING') RETURNING id`, uuid.New(), acct, 7_000_000_000+rand.Int64N(1_000_000_000),
		alias+" "+uniq("")).Scan(&id))
	e.dbs[alias] = id
	return id
}

func (e *env) dbPub(alias string) string {
	var pub string
	e.must(e.pool.QueryRow(e.ctx, `SELECT public_id::text FROM accurate_databases WHERE id = $1`, e.dbs[alias]).Scan(&pub))
	return pub
}

// program: INVOICE_ISSUED 10% (persentase hanya di data uji). Produk program berlaku di semua database uji.
func (e *env) program() {
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO loyalty_programs (public_id, code, name, status, effective_from, effective_to,
		  claim_window_days, activation_basis, value_source, expiry_policy)
		VALUES ($1, $2, 'Program Uji', 'ACTIVE', $3, $4, 90, 'INVOICE_ISSUED', 'DELIVERY_ORDER', 'NONE') RETURNING id`,
		uuid.New(), fmt.Sprintf("UJI_%d", rand.Int64N(1<<62)), e.base, e.base.AddDate(0, 0, 2)).Scan(&e.progID))
	_, err := e.pool.Exec(e.ctx, `INSERT INTO point_rule_versions (program_id, version_no, percentage, effective_from, created_by_admin_id)
		VALUES ($1, 1, 10, $2, $3)`, e.progID, e.base, e.adminID)
	e.must(err)
}

func (e *env) item(db, name string) int64 {
	key := db + "/" + name
	if id, ok := e.items[key]; ok {
		return id
	}
	id := int64(len(e.items) + 2001)
	e.items[key] = id
	_, err := e.pool.Exec(e.ctx, `INSERT INTO accurate_items (accurate_database_id, accurate_item_id, item_no, name)
		VALUES ($1, $2, $3, $4)`, e.dbs[db], id, "IT-"+name, "Barang "+name)
	e.must(err)
	_, err = e.pool.Exec(e.ctx, `INSERT INTO eligible_products (program_id, accurate_database_id, accurate_item_id,
		effective_from, created_by_admin_id) VALUES ($1, $2, $3, $4, $5)`, e.progID, e.dbs[db], id, e.base, e.adminID)
	e.must(err)
	return id
}

// member membuat member VERIFIED yang terhubung ke customer di database.
func (e *env) member(name, db string, customer int64) int64 {
	var u, m int64
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO member_users (public_id, name, phone_e164, account_status)
		VALUES ($1, $2, $3, 'VERIFIED') RETURNING id`, uuid.New(), "Member "+name,
		fmt.Sprintf("+62%d", 81_000_000_000+rand.Int64N(9_000_000_000))).Scan(&u))
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO memberships (public_id, member_user_id, membership_number, category, verified_at)
		VALUES ($1, $2, $3, 'AGENT', now()) RETURNING id`, uuid.New(), u, "UJI-"+uuid.NewString()).Scan(&m))
	_, err := e.pool.Exec(e.ctx, `INSERT INTO membership_customer_mappings (public_id, membership_id, accurate_database_id,
		  accurate_customer_id, status, match_method, linked_at, verified_at)
		VALUES ($1, $2, $3, $4, 'LINKED', 'ADMIN', $5, $5)`, uuid.New(), m, e.dbs[db], customer, e.base.AddDate(0, 0, -1))
	e.must(err)
	_, err = e.pool.Exec(e.ctx, `INSERT INTO accurate_customers (accurate_database_id, accurate_customer_id, customer_no, name)
		VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, e.dbs[db], customer, fmt.Sprintf("C-%d", customer), "Toko "+name)
	e.must(err)
	e.members[name] = m
	return m
}

// deliveryOrder: DO INVOICED dengan faktur, satu baris produk program qty × harga. price "" = harga kosong.
func (e *env) deliveryOrder(db, label, number string, customer int64, qty, price string) int64 {
	e.t.Helper()
	var doID, revID int64
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO delivery_orders (public_id, accurate_database_id, accurate_do_id, do_number,
		  trans_date, accurate_customer_id, customer_no, status, currency_code, inclusive_tax, current_revision_no)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'INVOICED', 'IDR', false, 1) RETURNING id`, uuid.New(), e.dbs[db],
		rand.Int64N(1<<40), number, e.base, customer, fmt.Sprintf("C-%d", customer)).Scan(&doID))
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO delivery_order_revisions (delivery_order_id, revision_no, payload_hash, change_type,
		accurate_customer_id) VALUES ($1, 1, $2, 'CREATED', $3) RETURNING id`, doID, []byte(uuid.NewString()), customer).Scan(&revID))
	var p *string
	if price != "" {
		p = &price
	}
	_, err := e.pool.Exec(e.ctx, `INSERT INTO delivery_order_lines (revision_id, line_no, accurate_item_id, item_no, item_name,
		quantity, unit_price) VALUES ($1, 1, $2, 'IT-A', 'Barang A', $3::numeric, $4::numeric)`, revID, e.item(db, "A"), qty, p)
	e.must(err)
	var inv int64
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO sales_invoices (accurate_database_id, accurate_invoice_id, invoice_number,
		trans_date) VALUES ($1, $2, $3, $4) RETURNING id`, e.dbs[db], rand.Int64N(1<<40), "INV-"+number, e.base).Scan(&inv))
	_, err = e.pool.Exec(e.ctx, `INSERT INTO sales_invoice_lines (sales_invoice_id, line_no, delivery_order_number,
		delivery_order_id) VALUES ($1, 1, $2, $3)`, inv, number, doID)
	e.must(err)
	e.dos[label] = doID
	return doID
}

func (e *env) eval(label string) *points.Result {
	e.t.Helper()
	r, err := e.pts.Evaluate(e.ctx, e.dos[label])
	if err != nil {
		e.t.Fatalf("evaluasi %s: %v", label, err)
	}
	return r
}

func (e *env) doPub(label string) string {
	var pub string
	e.must(e.pool.QueryRow(e.ctx, `SELECT public_id::text FROM delivery_orders WHERE id = $1`, e.dos[label]).Scan(&pub))
	return pub
}

// unlinkedReturn: retur tanpa referensi DO untuk customer, barang A.
func (e *env) unlinkedReturn(db, number string, customer int64, qty string) int64 {
	var id int64
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO sales_returns (accurate_database_id, accurate_return_id, return_number, trans_date,
		accurate_customer_id, review_status, review_since) VALUES ($1, $2, $3, $4, $5, 'PENDING_REVIEW', now()) RETURNING id`,
		e.dbs[db], rand.Int64N(1<<40), number, e.base.AddDate(0, 0, 1), customer).Scan(&id))
	_, err := e.pool.Exec(e.ctx, `INSERT INTO sales_return_lines (sales_return_id, line_no, accurate_item_id, quantity)
		VALUES ($1, 1, $2, $3::numeric)`, id, e.item(db, "A"), qty)
	e.must(err)
	return id
}

func (e *env) available(member string) int64 {
	var n int64
	err := e.pool.QueryRow(e.ctx, `SELECT available FROM point_balances WHERE membership_id = $1`, e.members[member]).Scan(&n)
	if err != nil && err != pgx.ErrNoRows {
		e.t.Fatal(err)
	}
	return n
}

// reasonCode membuat kode alasan adjustment uji (data uji, bukan data bisnis di kode).
func (e *env) reasonCode(requiresNote bool) string {
	// Kode alasan hanya huruf besar dan garis bawah (CHECK reason_codes_code_check).
	code := "UJI_" + strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return 'A' + (r - '0')
		}
		return r
	}, strings.ToUpper(uniq("")))
	_, err := e.pool.Exec(e.ctx, `INSERT INTO reason_codes (context, code, label, requires_note) VALUES
		('MANUAL_ADJUSTMENT', $1, 'Alasan uji', $2)`, code, requiresNote)
	e.must(err)
	return code
}

func (e *env) one(sql string, args ...any) int64 {
	e.t.Helper()
	var n int64
	if err := e.pool.QueryRow(e.ctx, sql, args...).Scan(&n); err != nil {
		e.t.Fatalf("%s: %v", sql, err)
	}
	return n
}

// seedAdmin membuat admin aktif dengan token akses langsung (alur masuk diuji di paket admin).
func (e *env) seedAdmin(perms []string, dbAliases ...string) (int64, string) {
	e.t.Helper()
	pub, sess := uuid.New(), uuid.New()
	var id, roleID int64
	all := len(dbAliases) == 0
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO admin_users (public_id, email, name, password_hash, totp_enabled_at, all_databases)
		VALUES ($1, $2, 'Admin Uji', 'x', now(), $3) RETURNING id`, pub, uniq("admin")+"@uji.local", all).Scan(&id))
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO roles (public_id, code, name) VALUES ($1, $2, 'Role Uji') RETURNING id`,
		uuid.New(), strings.ToUpper(uniq("UJI_"))).Scan(&roleID))
	_, err := e.pool.Exec(e.ctx, `INSERT INTO role_permissions (role_id, permission_code) SELECT $1, unnest($2::text[])`, roleID, perms)
	e.must(err)
	_, err = e.pool.Exec(e.ctx, `INSERT INTO admin_user_roles VALUES ($1, $2)`, id, roleID)
	e.must(err)
	for _, a := range dbAliases {
		_, err := e.pool.Exec(e.ctx, `INSERT INTO admin_data_scopes VALUES ($1, $2)`, id, e.dbs[a])
		e.must(err)
	}
	_, err = e.pool.Exec(e.ctx, `INSERT INTO admin_sessions (public_id, admin_user_id, refresh_token_hash, expires_at)
		VALUES ($1, $2, $3, now() + interval '1 hour')`, sess, id, []byte(uuid.NewString()))
	e.must(err)
	m := hmac.New(sha256.New, e.cfg.JWTSigningKey)
	m.Write([]byte("admin-access"))
	now := time.Now()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sid": sess.String(), "iss": "egafood-membership", "sub": pub.String(), "aud": []string{"admin"},
		"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
	}).SignedString(m.Sum(nil))
	e.must(err)
	return id, tok
}

type resp struct {
	Status int
	Body   map[string]any
	Raw    []byte
}

func (r resp) data() map[string]any { m, _ := r.Body["data"].(map[string]any); return m }
func (r resp) list() []any          { l, _ := r.Body["data"].([]any); return l }
func (r resp) meta() map[string]any { m, _ := r.Body["meta"].(map[string]any); return m }
func (r resp) code() string {
	e, _ := r.Body["error"].(map[string]any)
	s, _ := e["code"].(string)
	return s
}

func (e *env) do(method, path, token string, body any, hdr ...string) resp {
	e.t.Helper()
	var rd *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	} else {
		rd = bytes.NewReader(nil)
	}
	req, _ := http.NewRequest(method, e.srv.URL+"/api/v1"+path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(res.Body)
	out := resp{Status: res.StatusCode, Raw: buf.Bytes()}
	_ = json.Unmarshal(buf.Bytes(), &out.Body)
	return out
}

// expect memeriksa status dan kode error; reason (opsional) dicocokkan dengan error.details.reason.
func (e *env) expect(r resp, status int, code string, reason ...string) {
	e.t.Helper()
	if r.Status != status || (code != "" && r.code() != code) {
		e.t.Fatalf("harap %d %s, dapat %d %s", status, code, r.Status, string(r.Raw))
	}
	if len(reason) > 0 {
		er, _ := r.Body["error"].(map[string]any)
		d, _ := er["details"].(map[string]any)
		if d["reason"] != reason[0] {
			e.t.Fatalf("harap alasan %s, dapat %s", reason[0], string(r.Raw))
		}
	}
}

func idem() []string { return []string{"Idempotency-Key", uniq("idem-key-uji-")} }
