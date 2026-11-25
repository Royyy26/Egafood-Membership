package points

import (
	"bytes"
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/catalog"
	"egafood-membership/backend/internal/platform/config"
)

// Uji butuh database yang sudah `migrate up`, dihubungi sebagai role aplikasi:
//   TEST_DATABASE_URL=postgres://membership_app@localhost:55432/egafood_go?sslmode=disable
// Setiap uji membuat database Accurate, program, dan member sendiri dengan ID acak, sehingga uji bisa
// diulang tanpa membersihkan tabel. Program uji memakai rentang tanggal unik agar tidak tumpang tindih
// dengan program uji lain (V4: satu program per tanggal DO).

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
		AccurateMode: "fixture"}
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

type env struct {
	t       *testing.T
	ctx     context.Context
	pool    *pgxpool.Pool
	s       *Service
	adminID int64
	dbID    int64 // accurate_databases.id
	accDB   int64 // accurate_db_id
	clock   time.Time
	// Program uji: tanggal DO uji berada di dalam periode ini.
	progID   int64
	base     time.Time
	members  map[string]int64
	names    map[int64]string
	dos      map[string]int64
	items    map[string]int64
	rewardID int64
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
	e := &env{t: t, ctx: ctx, pool: pool, s: New(pool), members: map[string]int64{}, names: map[int64]string{},
		dos: map[string]int64{}, items: map[string]int64{}}
	e.clock = time.Date(2027, 1, 15, 3, 0, 0, 0, time.UTC)
	e.s.SetClock(func() time.Time { return e.clock })
	if err := pool.QueryRow(ctx, `SELECT id FROM admin_users ORDER BY id LIMIT 1`).Scan(&e.adminID); err != nil {
		t.Fatal(err)
	}
	var acct int64
	e.must(pool.QueryRow(ctx, `INSERT INTO accurate_accounts (public_id, auth_type, accurate_user_id, connection_status)
		VALUES ($1, 'OAUTH', $2, 'DISCONNECTED') RETURNING id`, uuid.New(), "uji-poin-"+uuid.NewString()).Scan(&acct))
	e.accDB = 8_000_000_000 + rand.Int64N(1_000_000_000)
	e.must(pool.QueryRow(ctx, `INSERT INTO accurate_databases (public_id, accurate_account_id, accurate_db_id, alias,
		  integration_status, sync_interval_minutes, point_processing_status, point_processing_pause_reason)
		VALUES ($1, $2, $3, $4, 'ACTIVE', 60, 'RUNNING', NULL) RETURNING id`, uuid.New(), acct, e.accDB,
		fmt.Sprintf("Perusahaan Uji %d", e.accDB)).Scan(&e.dbID))
	// Rentang tanggal unik per uji (hari ke-n sejak 3000-01-01) agar program uji tidak tumpang tindih.
	e.base = time.Date(3000, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, int(rand.Int64N(300_000))*3)
	return e
}

func (e *env) must(err error) {
	e.t.Helper()
	if err != nil {
		e.t.Fatal(err)
	}
}

// program membuat program uji. Persentase hanya ada di data uji (dokumen 20 §3.4).
func (e *env) program(basis string, holdDays int, expiry *int, percent string) {
	e.t.Helper()
	policy := "NONE"
	if expiry != nil {
		policy = "MONTHS_FROM_ACTIVATION"
	}
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO loyalty_programs (public_id, code, name, status, effective_from, effective_to,
		  claim_window_days, activation_basis, value_source, expiry_policy, expiry_months, redemption_hold_days)
		VALUES ($1, $2, 'Program Uji', 'ACTIVE', $3, $4, 90, $5, 'DELIVERY_ORDER', $6, $7, $8) RETURNING id`,
		uuid.New(), fmt.Sprintf("UJI_%d", rand.Int64N(1<<62)), e.base, e.base.AddDate(0, 0, 2), basis, policy, expiry,
		holdDays).Scan(&e.progID))
	_, err := e.pool.Exec(e.ctx, `INSERT INTO point_rule_versions (program_id, version_no, percentage, effective_from, created_by_admin_id)
		VALUES ($1, 1, $2::numeric, $3, $4)`, e.progID, percent, e.base, e.adminID)
	e.must(err)
}

func (e *env) item(name string, eligible bool) int64 {
	if id, ok := e.items[name]; ok {
		return id
	}
	id := int64(len(e.items) + 1001)
	e.items[name] = id
	if eligible {
		_, err := e.pool.Exec(e.ctx, `INSERT INTO eligible_products (program_id, accurate_database_id, accurate_item_id,
			effective_from, created_by_admin_id) VALUES ($1, $2, $3, $4, $5)`, e.progID, e.dbID, id, e.base, e.adminID)
		e.must(err)
	}
	return id
}

// member membuat member VERIFIED berkategori CUSTOMER.
func (e *env) member(name string) int64 {
	if id, ok := e.members[name]; ok {
		return id
	}
	var u, m int64
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO member_users (public_id, name, phone_e164, account_status)
		VALUES ($1, $2, $3, 'VERIFIED') RETURNING id`, uuid.New(), "Member "+name,
		fmt.Sprintf("+62%d", 81_000_000_000+rand.Int64N(9_000_000_000))).Scan(&u))
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO memberships (public_id, member_user_id, membership_number, category, verified_at)
		VALUES ($1, $2, $3, 'CUSTOMER', now()) RETURNING id`, uuid.New(), u, "UJI-"+uuid.NewString()).Scan(&m))
	e.members[name] = m
	e.names[m] = name
	return m
}

// link membuat mapping LINKED member ↔ customer.
func (e *env) link(member string, customer int64, linkedAt time.Time) int64 {
	var id int64
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO membership_customer_mappings (public_id, membership_id, accurate_database_id,
		  accurate_customer_id, status, match_method, linked_at, verified_at)
		VALUES ($1, $2, $3, $4, 'LINKED', 'ADMIN', $5, $5) RETURNING id`, uuid.New(), e.member(member), e.dbID, customer,
		linkedAt).Scan(&id))
	return id
}

// deliveryOrder membuat DO dengan satu revisi.
type doLine struct {
	item       string
	eligible   bool
	qty, price string
	disc, cash *string
	tax        *string
}

type doSpec struct {
	label        string
	customer     int64
	status       string
	day          int // hari ke-n dalam periode program
	currency     string
	inclusiveTax *bool
	header       *string
	lines        []doLine
}

func (e *env) deliveryOrder(sp doSpec) int64 {
	e.t.Helper()
	if sp.currency == "" {
		sp.currency = "IDR"
	}
	if sp.inclusiveTax == nil {
		sp.inclusiveTax = ptr(false)
	}
	var doID, revID int64
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO delivery_orders (public_id, accurate_database_id, accurate_do_id, do_number,
		  trans_date, accurate_customer_id, status, currency_code, inclusive_tax, header_cash_discount, current_revision_no)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), $8, $9, $10::numeric, 1) RETURNING id`,
		uuid.New(), e.dbID, rand.Int64N(1<<40), sp.label, e.base.AddDate(0, 0, sp.day), sp.customer, sp.status, sp.currency,
		sp.inclusiveTax, sp.header).Scan(&doID))
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO delivery_order_revisions (delivery_order_id, revision_no, payload_hash, change_type,
		accurate_customer_id) VALUES ($1, 1, $2, 'CREATED', $3) RETURNING id`, doID, []byte(uuid.NewString()), sp.customer).Scan(&revID))
	e.lines(revID, sp.lines)
	e.dos[sp.label] = doID
	return doID
}

func (e *env) lines(revID int64, ls []doLine) {
	for i, l := range ls {
		_, err := e.pool.Exec(e.ctx, `INSERT INTO delivery_order_lines (revision_id, line_no, accurate_item_id, quantity, unit_price,
			disc_percent, cash_discount, tax_amount) VALUES ($1, $2, $3, $4::numeric, $5::numeric, $6::numeric, $7::numeric, $8::numeric)`,
			revID, i+1, e.item(l.item, l.eligible), l.qty, nullStr(l.price), l.disc, l.cash, l.tax)
		e.must(err)
	}
}

func nullStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// revise menambah revisi baru dengan baris baru (seperti sinkron menemukan hash berbeda).
func (e *env) revise(label string, set string, args []any, ls []doLine) {
	e.t.Helper()
	doID := e.dos[label]
	var rev int
	e.must(e.pool.QueryRow(e.ctx, `UPDATE delivery_orders SET current_revision_no = current_revision_no + 1, last_evaluated_at = NULL
		WHERE id = $1 RETURNING current_revision_no`, doID).Scan(&rev))
	if set != "" {
		_, err := e.pool.Exec(e.ctx, `UPDATE delivery_orders SET `+set+` WHERE id = $1`, append([]any{doID}, args...)...)
		e.must(err)
	}
	var revID int64
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO delivery_order_revisions (delivery_order_id, revision_no, payload_hash, change_type)
		VALUES ($1, $2, $3, 'UPDATED') RETURNING id`, doID, rev, []byte(uuid.NewString())).Scan(&revID))
	if ls != nil {
		e.lines(revID, ls)
	} else {
		// Salin baris revisi sebelumnya.
		_, err := e.pool.Exec(e.ctx, `INSERT INTO delivery_order_lines (revision_id, line_no, accurate_item_id, quantity, unit_price,
			  disc_percent, cash_discount, tax_amount)
			SELECT $2, line_no, accurate_item_id, quantity, unit_price, disc_percent, cash_discount, tax_amount
			FROM delivery_order_lines WHERE revision_id = (SELECT id FROM delivery_order_revisions
			  WHERE delivery_order_id = $1 AND revision_no = $3)`, doID, revID, rev-1)
		e.must(err)
	}
}

// invoice membuat faktur yang menunjuk DO.
func (e *env) invoice(label string, paid *bool) int64 {
	var id int64
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO sales_invoices (accurate_database_id, accurate_invoice_id, invoice_number, trans_date,
		is_paid) VALUES ($1, $2, $3, $4, $5) RETURNING id`, e.dbID, rand.Int64N(1<<40), "INV-"+label, e.base, paid).Scan(&id))
	_, err := e.pool.Exec(e.ctx, `INSERT INTO sales_invoice_lines (sales_invoice_id, line_no, delivery_order_number, delivery_order_id)
		VALUES ($1, 1, $2, $3)`, id, label, e.dos[label])
	e.must(err)
	return id
}

// salesReturn membuat retur atas DO.
func (e *env) salesReturn(label, number, item, qty string) {
	var id int64
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO sales_returns (accurate_database_id, accurate_return_id, return_number, trans_date,
		delivery_order_number, delivery_order_id) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`, e.dbID, rand.Int64N(1<<40),
		number, e.base, label, e.dos[label]).Scan(&id))
	_, err := e.pool.Exec(e.ctx, `INSERT INTO sales_return_lines (sales_return_id, line_no, accurate_item_id, quantity)
		VALUES ($1, 1, $2, $3::numeric)`, id, e.items[item], qty)
	e.must(err)
}

func (e *env) eval(label string) *Result {
	e.t.Helper()
	r, err := e.s.Evaluate(e.ctx, e.dos[label])
	if err != nil {
		e.t.Fatalf("evaluasi %s: %v", label, err)
	}
	return r
}

// balances: [pending, available, debt].
func (e *env) balances(member string) [3]int64 {
	var b [3]int64
	err := e.pool.QueryRow(e.ctx, `SELECT pending, available, point_debt FROM point_balances WHERE membership_id = $1`,
		e.member(member)).Scan(&b[0], &b[1], &b[2])
	if err != nil && err.Error() != "no rows in result set" {
		e.t.Fatal(err)
	}
	return b
}

// redeem: penukaran untuk uji (modul redemption dibangun di I-5). Memakai FIFO lot dan kunci saldo yang sama.
func (e *env) redeem(member string, pts int64) {
	e.t.Helper()
	m := e.member(member)
	if e.rewardID == 0 {
		e.must(e.pool.QueryRow(e.ctx, `INSERT INTO rewards (public_id, name, required_points, status) VALUES ($1, 'Hadiah Uji', 1, 'ACTIVE')
			RETURNING id`, uuid.New()).Scan(&e.rewardID))
	}
	tx, err := e.pool.Begin(e.ctx)
	e.must(err)
	defer func() { _ = tx.Rollback(e.ctx) }()
	b := newBook(tx, e.clock)
	e.must(b.lockMembers(e.ctx, m))
	bal := b.bal[m]
	if bal.available < pts || bal.debt != 0 {
		e.t.Fatalf("penukaran %d ditolak: available %d, utang %d", pts, bal.available, bal.debt)
	}
	var red, led int64
	e.must(tx.QueryRow(e.ctx, `INSERT INTO redemptions (public_id, redemption_number, membership_id, reward_id, points_used,
		reward_snapshot, idempotency_key) VALUES ($1, $2, $3, $4, $5, '{}', $6) RETURNING id`,
		uuid.New(), "RDM-"+uuid.NewString(), m, e.rewardID, pts, uuid.NewString()).Scan(&red))
	e.must(tx.QueryRow(e.ctx, `INSERT INTO point_ledger (ledger_uid, membership_id, entry_type, bucket, points, bucket_balance_before,
		  bucket_balance_after, source_type, redemption_id, idempotency_key, created_by_type)
		VALUES ($1, $2, 'REDEMPTION', 'AVAILABLE', $3, $4, $5, 'REDEMPTION', $6, $7, 'MEMBER') RETURNING id`,
		uuid.New(), m, -pts, bal.available, bal.available-pts, red, fmt.Sprintf("REDEMPTION:%d", red)).Scan(&led))
	e.must(b.consume(e.ctx, m, pts, 0, led))
	bal.add(AVAILABLE, -pts)
	bal.redeemed += pts
	e.must(b.flush(e.ctx))
	e.must(tx.Commit(e.ctx))
}

// invariants: §4.7 untuk member uji ini, ditambah utang per accrual = saldo utang (dokumen 20 §8.1).
func (e *env) invariants() []string {
	e.t.Helper()
	ids := make([]int64, 0, len(e.members))
	for _, m := range e.members {
		ids = append(ids, m)
	}
	ds, err := e.s.reconcile(e.ctx, ids)
	e.must(err)
	var out []string
	for _, d := range ds {
		if d.Member != nil && e.names[*d.Member] != "" {
			out = append(out, d.Check+": "+e.names[*d.Member]+" "+d.Detail)
		}
	}
	for name, m := range e.members {
		var bad bool
		e.must(e.pool.QueryRow(e.ctx, `SELECT
			  EXISTS (SELECT 1 FROM point_ledger WHERE membership_id = $1 AND bucket = 'DEBT' AND source_type = 'ACCRUAL'
			          GROUP BY point_accrual_id HAVING sum(points) < 0)
			  OR (SELECT COALESCE(sum(points), 0) FROM point_ledger WHERE membership_id = $1 AND bucket = 'DEBT')
			     <> COALESCE((SELECT point_debt FROM point_balances WHERE membership_id = $1), 0)`, m).Scan(&bad))
		if bad {
			out = append(out, name+": utang per accrual tidak cocok dengan saldo utang")
		}
	}
	return out
}
