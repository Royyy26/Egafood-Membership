package points

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Posting ledger (dokumen 20 §4). Satu book = satu transaksi database. Saldo member dikunci lebih dulu
// (FOR UPDATE, urut membership_id) sebelum baris accrual, sesuai urutan kunci §4.6.

const (
	PENDING   = "PENDING"
	AVAILABLE = "AVAILABLE"
	DEBT      = "DEBT"
)

type balance struct {
	pending, available, debt            int64
	earned, redeemed, expired, reversed int64
	dPending, dAvailable, dDebt         int64 // untuk audit/uji: perubahan dalam book ini
	changed                             bool
}

func (b *balance) get(bucket string) int64 {
	switch bucket {
	case PENDING:
		return b.pending
	case AVAILABLE:
		return b.available
	}
	return b.debt
}

func (b *balance) add(bucket string, pts int64) {
	switch bucket {
	case PENDING:
		b.pending += pts
		b.dPending += pts
	case AVAILABLE:
		b.available += pts
		b.dAvailable += pts
	default:
		b.debt += pts
		b.dDebt += pts
	}
	b.changed = true
}

// accRef: accrual yang ditunjuk satu baris ledger.
type accRef struct {
	id, doID, dbID int64
}

// step: penomoran kunci ledger satu evaluasi (MP-1): ACCRUAL:{accrual}:E{evaluation_no}:{seq}.
type step struct {
	accrualID int64
	evalNo    int
	seq       int
	rows      int
	related   *string // nomor retur pada ADJUSTMENT/REVERSAL (Contoh 3)
	expiresAt *time.Time
	prefix    string // bukan evaluasi (mis. pelunasan setelah adjustment manual): "{prefix}:{seq}"
}

func (st *step) key() string {
	k := fmt.Sprintf("ACCRUAL:%d:E%d:%d", st.accrualID, st.evalNo, st.seq)
	if st.prefix != "" {
		k = fmt.Sprintf("%s:%d", st.prefix, st.seq)
	}
	st.seq++
	return k
}

type cntKey struct{ acc, member int64 }

// counters: Σ ledger mesin (source ACCRUAL) per (accrual, member) dan bucket (§4.1).
type counters struct{ p, a, d int64 }

// Row: baris ledger yang diposting book ini (untuk uji dan audit).
type Row struct {
	ID      int64
	Member  int64
	Entry   string
	Bucket  string
	Points  int64
	Accrual int64
	Key     string
}

type book struct {
	tx   pgx.Tx
	now  time.Time
	bal  map[int64]*balance
	cnt  map[cntKey]*counters
	rows []Row
}

func newBook(tx pgx.Tx, now time.Time) *book {
	return &book{tx: tx, now: now, bal: map[int64]*balance{}, cnt: map[cntKey]*counters{}}
}

// lockMembers memastikan baris saldo ada lalu menguncinya, urut membership_id.
func (b *book) lockMembers(ctx context.Context, ids ...int64) error {
	uniq := map[int64]bool{}
	var list []int64
	for _, id := range ids {
		if id != 0 && !uniq[id] {
			if _, ok := b.bal[id]; !ok {
				uniq[id] = true
				list = append(list, id)
			}
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i] < list[j] })
	for _, id := range list {
		if _, err := b.tx.Exec(ctx, `INSERT INTO point_balances (membership_id) VALUES ($1) ON CONFLICT DO NOTHING`, id); err != nil {
			return err
		}
		v := &balance{}
		if err := b.tx.QueryRow(ctx, `SELECT pending, available, point_debt, lifetime_earned, lifetime_redeemed,
			lifetime_expired, lifetime_reversed FROM point_balances WHERE membership_id = $1 AND point_type = 'REWARD'
			FOR UPDATE`, id).Scan(&v.pending, &v.available, &v.debt, &v.earned, &v.redeemed, &v.expired, &v.reversed); err != nil {
			return err
		}
		b.bal[id] = v
	}
	return nil
}

func (b *book) counters(ctx context.Context, acc, member int64) (*counters, error) {
	k := cntKey{acc, member}
	if c, ok := b.cnt[k]; ok {
		return c, nil
	}
	c := &counters{}
	if err := b.tx.QueryRow(ctx, `SELECT
		  COALESCE(sum(points) FILTER (WHERE bucket = 'PENDING'), 0)::bigint,
		  COALESCE(sum(points) FILTER (WHERE bucket = 'AVAILABLE'), 0)::bigint,
		  COALESCE(sum(points) FILTER (WHERE bucket = 'DEBT'), 0)::bigint
		FROM point_ledger WHERE point_accrual_id = $1 AND membership_id = $2 AND source_type = 'ACCRUAL'`,
		acc, member).Scan(&c.p, &c.a, &c.d); err != nil {
		return nil, err
	}
	b.cnt[k] = c
	return c, nil
}

// post menulis satu baris ledger mesin. Bucket AVAILABLE positif membentuk lot baru (TD-09).
// Lifetime: earned = penambahan siap ditukar dari accrual (termasuk menghapus utang sendiri); reversed =
// pengurangan siap ditukar dari accrual dan utang yang dicatat (I3a-3, dokumen 26).
func (b *book) post(ctx context.Context, m int64, entry, bucket string, pts int64, ref accRef, st *step) (int64, error) {
	if pts == 0 {
		return 0, nil
	}
	bal := b.bal[m]
	if bal == nil {
		return 0, fmt.Errorf("saldo member %d belum dikunci", m)
	}
	before := bal.get(bucket)
	after := before + pts
	if after < 0 {
		return 0, fmt.Errorf("saldo %s member %d menjadi negatif (%d %+d)", bucket, m, before, pts)
	}
	key := st.key()
	var related *string
	if entry == "ADJUSTMENT" || entry == "REVERSAL" {
		related = st.related
	}
	var id int64
	if err := b.tx.QueryRow(ctx, `INSERT INTO point_ledger (ledger_uid, membership_id, entry_type, bucket, points,
		  bucket_balance_before, bucket_balance_after, source_type, point_accrual_id, accurate_database_id, delivery_order_id,
		  related_document_no, idempotency_key, created_by_type, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'ACCRUAL', $8, $9, $10, $11, $12, 'SYSTEM', $13) RETURNING id`,
		uuid.New(), m, entry, bucket, pts, before, after, ref.id, ref.dbID, ref.doID, related, key, b.now).Scan(&id); err != nil {
		return 0, err
	}
	bal.add(bucket, pts)
	switch {
	case bucket == AVAILABLE && pts > 0 && entry != "DEBT_OFFSET":
		bal.earned += pts
	case bucket == AVAILABLE && pts < 0 && entry != "DEBT_OFFSET":
		bal.reversed -= pts
	case bucket == DEBT && entry == "DEBT_RECORDED":
		bal.reversed += pts
	case bucket == DEBT && pts < 0 && entry != "DEBT_OFFSET":
		bal.earned -= pts
	}
	if c, ok := b.cnt[cntKey{ref.id, m}]; ok {
		switch bucket {
		case PENDING:
			c.p += pts
		case AVAILABLE:
			c.a += pts
		default:
			c.d += pts
		}
	}
	if bucket == AVAILABLE && pts > 0 {
		if _, err := b.tx.Exec(ctx, `INSERT INTO point_lots (membership_id, source_ledger_id, accurate_database_id,
			original_points, remaining_points, earned_at, expires_at) VALUES ($1, $2, $3, $4, $4, $5, $6)`,
			m, id, ref.dbID, pts, b.now, st.expiresAt); err != nil {
			return 0, err
		}
	}
	st.rows++
	b.rows = append(b.rows, Row{ID: id, Member: m, Entry: entry, Bucket: bucket, Points: pts, Accrual: ref.id, Key: key})
	return id, nil
}

// consume mengambil poin dari lot FIFO (kedaluwarsa paling dekat, lalu tertua). onlyAcc ≠ 0: hanya lot
// yang dibentuk accrual itu.
func (b *book) consume(ctx context.Context, m int64, pts int64, onlyAcc int64, ledgerID int64) error {
	rows, err := b.tx.Query(ctx, `SELECT l.id, l.remaining_points FROM point_lots l
		JOIN point_ledger s ON s.id = l.source_ledger_id
		WHERE l.membership_id = $1 AND l.remaining_points > 0 AND ($2 = 0 OR s.point_accrual_id = $2)
		ORDER BY l.expires_at NULLS LAST, l.earned_at, l.id FOR UPDATE OF l`, m, onlyAcc)
	if err != nil {
		return err
	}
	type lot struct{ id, rem int64 }
	lots, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (lot, error) {
		var v lot
		return v, r.Scan(&v.id, &v.rem)
	})
	if err != nil {
		return err
	}
	left := pts
	for _, l := range lots {
		if left == 0 {
			break
		}
		take := min(left, l.rem)
		if _, err := b.tx.Exec(ctx, `UPDATE point_lots SET remaining_points = remaining_points - $2 WHERE id = $1`,
			l.id, take); err != nil {
			return err
		}
		if _, err := b.tx.Exec(ctx, `INSERT INTO point_lot_consumptions (lot_id, ledger_id, points, created_at)
			VALUES ($1, $2, $3, $4)`, l.id, ledgerID, take, b.now); err != nil {
			return err
		}
		left -= take
	}
	if left != 0 {
		return fmt.Errorf("lot member %d tidak cukup: kurang %d", m, left)
	}
	return nil
}

// ownLots: sisa lot member yang dibentuk accrual ini.
func (b *book) ownLots(ctx context.Context, m, acc int64) (int64, error) {
	var n int64
	err := b.tx.QueryRow(ctx, `SELECT COALESCE(sum(l.remaining_points), 0)::bigint FROM point_lots l
		JOIN point_ledger s ON s.id = l.source_ledger_id
		WHERE l.membership_id = $1 AND s.point_accrual_id = $2 AND l.remaining_points > 0`, m, acc).Scan(&n)
	return n, err
}

// expiredOf: poin lot accrual ini (milik member) yang sudah kedaluwarsa.
func (b *book) expiredOf(ctx context.Context, m, acc int64) (int64, error) {
	var n int64
	err := b.tx.QueryRow(ctx, `SELECT COALESCE(sum(c.points), 0)::bigint FROM point_lot_consumptions c
		JOIN point_ledger e ON e.id = c.ledger_id AND e.entry_type = 'EXPIRATION'
		JOIN point_lots l ON l.id = c.lot_id
		JOIN point_ledger s ON s.id = l.source_ledger_id
		WHERE l.membership_id = $1 AND s.point_accrual_id = $2`, m, acc).Scan(&n)
	return n, err
}

// offsetDebt: §4.4 pelunasan utang. Utang dihitung per (member, accrual), tertua dulu, termasuk accrual yang
// sudah berpindah pemilik (SC-21).
func (b *book) offsetDebt(ctx context.Context, m int64, st *step) error {
	bal := b.bal[m]
	if bal.debt == 0 || bal.available == 0 {
		return nil
	}
	rows, err := b.tx.Query(ctx, `SELECT g.acc, a.delivery_order_id, a.accurate_database_id FROM (
		  SELECT point_accrual_id AS acc FROM point_ledger
		  WHERE membership_id = $1 AND bucket = 'DEBT' AND source_type = 'ACCRUAL'
		  GROUP BY point_accrual_id HAVING sum(points) > 0) g
		JOIN point_accruals a ON a.id = g.acc ORDER BY g.acc`, m)
	if err != nil {
		return err
	}
	refs, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (accRef, error) {
		var v accRef
		return v, r.Scan(&v.id, &v.doID, &v.dbID)
	})
	if err != nil {
		return err
	}
	for _, ref := range refs {
		if bal.available == 0 {
			return nil
		}
		c, err := b.counters(ctx, ref.id, m)
		if err != nil {
			return err
		}
		o := min(c.d, bal.available)
		if o <= 0 {
			continue
		}
		id, err := b.post(ctx, m, "DEBT_OFFSET", AVAILABLE, -o, ref, st)
		if err != nil {
			return err
		}
		if err := b.consume(ctx, m, o, 0, id); err != nil {
			return err
		}
		if _, err := b.post(ctx, m, "DEBT_OFFSET", DEBT, -o, ref, st); err != nil {
			return err
		}
	}
	return nil
}

// owned: keadaan satu accrual untuk satu pemilik selama posting.
type owned struct {
	ref      accRef
	member   int64
	absorbed int64 // W, §4.1
	ever     bool  // sudah pernah diposting untuk pemilik ini (EARNING hanya sekali)
}

// reduceAvailable: §4.3 lot sendiri → bagian kedaluwarsa (tanpa ledger) → utang → pelunasan.
func (b *book) reduceAvailable(ctx context.Context, o *owned, x int64, entry string, st *step) error {
	own, err := b.ownLots(ctx, o.member, o.ref.id)
	if err != nil {
		return err
	}
	if t := min(x, own); t > 0 {
		id, err := b.post(ctx, o.member, entry, AVAILABLE, -t, o.ref, st)
		if err != nil {
			return err
		}
		if err := b.consume(ctx, o.member, t, o.ref.id, id); err != nil {
			return err
		}
		x -= t
	}
	if x == 0 {
		return nil
	}
	exp, err := b.expiredOf(ctx, o.member, o.ref.id)
	if err != nil {
		return err
	}
	if ab := min(x, max(exp-o.absorbed, 0)); ab > 0 {
		o.absorbed += ab // EC-R8: retur atas poin yang sudah hangus tidak menimbulkan utang
		x -= ab
	}
	if x == 0 {
		return nil
	}
	if _, err := b.post(ctx, o.member, "DEBT_RECORDED", DEBT, x, o.ref, st); err != nil {
		return err
	}
	return b.offsetDebt(ctx, o.member, st)
}

// increaseAvailable: §4.4 hapus utang sendiri → kembalikan W → lot baru → pelunasan.
func (b *book) increaseAvailable(ctx context.Context, o *owned, y int64, entry string, st *step) error {
	c, err := b.counters(ctx, o.ref.id, o.member)
	if err != nil {
		return err
	}
	if r := min(y, c.d); r > 0 {
		if _, err := b.post(ctx, o.member, entry, DEBT, -r, o.ref, st); err != nil {
			return err
		}
		y -= r
	}
	if w := min(y, o.absorbed); w > 0 {
		o.absorbed -= w // yang sudah kedaluwarsa tetap kedaluwarsa
		y -= w
	}
	if y == 0 {
		return nil
	}
	if _, err := b.post(ctx, o.member, entry, AVAILABLE, y, o.ref, st); err != nil {
		return err
	}
	return b.offsetDebt(ctx, o.member, st)
}

func bucketsOf(state string) (wantPending, wantAvailable bool) {
	switch state {
	case "PENDING", "ON_HOLD":
		return true, false
	case "AVAILABLE", "ADJUSTED":
		return false, true
	}
	return false, false
}

// postTarget: §4.2 posting(m, target, state) untuk satu pemilik.
func (b *book) postTarget(ctx context.Context, o *owned, target int64, state string, st *step) error {
	c, err := b.counters(ctx, o.ref.id, o.member)
	if err != nil {
		return err
	}
	rowsBefore := st.rows
	wp, wa := bucketsOf(state)
	var wantP, wantA int64
	if wp {
		wantP = target
	}
	if wa {
		wantA = target
	}
	dp := wantP - c.p
	da := wantA - (c.a - c.d - o.absorbed)
	switch {
	case dp < 0 && da > 0: // aktivasi
		mv := min(-dp, da)
		if _, err := b.post(ctx, o.member, "ACTIVATION", PENDING, -mv, o.ref, st); err != nil {
			return err
		}
		if err := b.increaseAvailable(ctx, o, mv, "ACTIVATION", st); err != nil {
			return err
		}
		dp += mv
		da -= mv
	case da < 0 && dp > 0: // deaktivasi (B6.3)
		mv := min(-da, dp)
		if err := b.reduceAvailable(ctx, o, mv, "DEACTIVATION", st); err != nil {
			return err
		}
		if _, err := b.post(ctx, o.member, "DEACTIVATION", PENDING, mv, o.ref, st); err != nil {
			return err
		}
		dp -= mv
		da += mv
	}
	up, down := "ADJUSTMENT", "ADJUSTMENT"
	if !o.ever {
		up = "EARNING"
	}
	if target == 0 {
		down = "REVERSAL"
	}
	if dp > 0 {
		if _, err := b.post(ctx, o.member, up, PENDING, dp, o.ref, st); err != nil {
			return err
		}
	} else if dp < 0 {
		if _, err := b.post(ctx, o.member, down, PENDING, dp, o.ref, st); err != nil {
			return err
		}
	}
	if da > 0 {
		if err := b.increaseAvailable(ctx, o, da, up, st); err != nil {
			return err
		}
	} else if da < 0 {
		if err := b.reduceAvailable(ctx, o, -da, down, st); err != nil {
			return err
		}
	}
	if st.rows > rowsBefore {
		o.ever = true
	}
	return nil
}

// syncOthers: pelunasan utang menulis ledger pada accrual lain (§4.4). Counter accrual itu (cache untuk
// pemilik saat ini, §4.1) dihitung ulang dari ledger dalam transaksi yang sama.
func (b *book) syncOthers(ctx context.Context, skip int64) error {
	seen := map[int64]bool{skip: true}
	for _, r := range b.rows {
		if seen[r.Accrual] || r.Accrual == 0 {
			continue
		}
		seen[r.Accrual] = true
		if _, err := b.tx.Exec(ctx, `UPDATE point_accruals a SET
			  posted_pending = COALESCE(l.p, 0), posted_available = COALESCE(l.a, 0), posted_debt = COALESCE(l.d, 0),
			  updated_at = $2
			FROM (SELECT sum(points) FILTER (WHERE bucket = 'PENDING') AS p, sum(points) FILTER (WHERE bucket = 'AVAILABLE') AS a,
			        sum(points) FILTER (WHERE bucket = 'DEBT') AS d
			      FROM point_ledger x JOIN point_accruals y ON y.id = x.point_accrual_id AND y.membership_id = x.membership_id
			      WHERE x.point_accrual_id = $1 AND x.source_type = 'ACCRUAL') l
			WHERE a.id = $1`, r.Accrual, b.now); err != nil {
			return err
		}
	}
	return nil
}

// flush menulis saldo yang berubah.
func (b *book) flush(ctx context.Context) error {
	ids := make([]int64, 0, len(b.bal))
	for id, v := range b.bal {
		if v.changed {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		v := b.bal[id]
		if _, err := b.tx.Exec(ctx, `UPDATE point_balances SET pending = $2, available = $3, point_debt = $4,
			lifetime_earned = $5, lifetime_redeemed = $6, lifetime_expired = $7, lifetime_reversed = $8,
			version = version + 1, updated_at = $9 WHERE membership_id = $1 AND point_type = 'REWARD'`,
			id, v.pending, v.available, v.debt, v.earned, v.redeemed, v.expired, v.reversed, b.now); err != nil {
			return err
		}
	}
	return nil
}
