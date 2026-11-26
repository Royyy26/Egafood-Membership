package mapping

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/members"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/points"
)

// customer: baris accurate_customers beserta databasenya.
type customer struct {
	RowID     int64
	DBID      int64
	DBPublic  uuid.UUID
	DBName    string
	DBActive  bool
	CustID    int64
	No        *string
	Name      string
	Mobile    *string
	WA        *string
	Suspended bool
	Deleted   bool
	SyncedAt  time.Time
}

const customerCols = `c.id, db.id, db.public_id, db.alias, db.integration_status = 'ACTIVE', c.accurate_customer_id, c.customer_no,
	c.name, c.mobile_phone_e164, c.whatsapp_no_e164, c.suspended, c.deleted_in_source, c.synced_at`

const customerFrom = ` FROM accurate_customers c JOIN accurate_databases db ON db.id = c.accurate_database_id `

func scanCustomer(r pgx.Row) (*customer, error) {
	c := &customer{}
	err := r.Scan(&c.RowID, &c.DBID, &c.DBPublic, &c.DBName, &c.DBActive, &c.CustID, &c.No, &c.Name, &c.Mobile, &c.WA,
		&c.Suspended, &c.Deleted, &c.SyncedAt)
	return c, err
}

func collectCustomers(rows pgx.Rows) ([]*customer, error) {
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (*customer, error) { return scanCustomer(r) })
}

func (c *customer) phoneMatch(p string) bool {
	return (c.Mobile != nil && *c.Mobile == p) || (c.WA != nil && *c.WA == p)
}

// sharedPhone: HP dipakai lebih dari N customer di database aktif (TD-26, N dari konfigurasi).
func sharedPhone(ctx context.Context, q db.Q, phone string) (bool, int, error) {
	n, err := setting[int64](ctx, q, "mapping.shared_phone_max_customers")
	if err != nil {
		return false, 0, err
	}
	var count int
	if err := q.QueryRow(ctx, `SELECT count(*)`+customerFrom+`WHERE db.integration_status = 'ACTIVE' AND NOT c.deleted_in_source
		AND (c.mobile_phone_e164 = $1 OR c.whatsapp_no_e164 = $1)`, phone).Scan(&count); err != nil {
		return false, 0, err
	}
	return int64(count) > n, count, nil
}

func excludedNow(ctx context.Context, q db.Q, dbID, custID int64, today time.Time) (bool, error) {
	var ex bool
	err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM excluded_customers WHERE accurate_database_id = $1
		AND accurate_customer_id = $2 AND effective_from <= $3 AND (effective_to IS NULL OR effective_to > $3))`,
		dbID, custID, today).Scan(&ex)
	return ex, err
}

func dateOf(t time.Time) time.Time {
	t = t.In(time.Local)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// Hasil pengajuan (LinkResult.result).
const (
	resLinked   = "LINKED"
	resPending  = "PENDING"
	resNotFound = "NOT_FOUND"
)

// Jalur pengajuan (B4.1).
const (
	viaPhone  = "PHONE"
	viaNumber = "NUMBER"
	viaManual = "MANUAL"
)

type submitIn struct {
	via     string
	uploads []uuid.UUID
	note    *string
}

type submitOut struct {
	result    string
	mappingID int64
	conflict  bool // customer dipegang mapping aktif member lain (RG-7)
}

// submit: pemeriksaan B4.2 lalu mapping baru. Database tidak aktif, customer terhapus atau dikecualikan → hasil
// seragam NOT_FOUND. Customer dipegang member lain → PENDING tanpa baris baru (indeks SK-6), dicatat di audit log.
// Hubungkan otomatis hanya bila mapping.auto_link_enabled, HP cocok, HP tidak dipakai banyak customer, customer
// tidak disuspend, dan poin yang diklaim tidak melewati ambang (RM-2); selain itu antre verifikasi admin.
func (s *Service) submit(ctx context.Context, tx pgx.Tx, m *members.Member, c *customer, in submitIn) (*submitOut, error) {
	now := s.now()
	today := dateOf(now)
	if !c.DBActive || c.Deleted {
		return &submitOut{result: resNotFound}, nil
	}
	ex, err := excludedNow(ctx, tx, c.DBID, c.CustID, today)
	if err != nil || ex {
		return &submitOut{result: resNotFound}, err
	}
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('mapping-customer'), hashtext(format('%s:%s', $1::bigint, $2::bigint)))`,
		c.DBID, c.CustID); err != nil {
		return nil, err
	}
	var holder, holderMember int64
	var holderStatus string
	err = tx.QueryRow(ctx, `SELECT id, membership_id, status FROM membership_customer_mappings WHERE accurate_database_id = $1
		AND accurate_customer_id = $2 AND status IN ('PENDING_VERIFICATION','WAITING_MEMBER_DOCUMENT','LINKED','SUSPENDED')`,
		c.DBID, c.CustID).Scan(&holder, &holderMember, &holderStatus)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
	case err != nil:
		return nil, err
	case holderMember == m.MembershipID:
		res := resPending
		if holderStatus == "LINKED" {
			res = resLinked
		}
		return &submitOut{result: res, mappingID: holder}, nil
	default:
		uid := m.UserID
		return &submitOut{result: resPending, conflict: true}, admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "MEMBER",
			ActorID: &uid, Action: "customer_mapping.conflict_attempt", EntityType: entityMapping, DBID: &c.DBID,
			After: map[string]any{"via": in.via, "held_by_mapping": holder}})
	}

	auto, err := setting[bool](ctx, tx, "mapping.auto_link_enabled")
	if err != nil {
		return nil, err
	}
	threshold, err := setting[int64](ctx, tx, "mapping.claim_approval_threshold_points")
	if err != nil {
		return nil, err
	}
	shared, _, err := sharedPhone(ctx, tx, m.Phone)
	if err != nil {
		return nil, err
	}
	match := c.phoneMatch(m.Phone)
	link := auto && in.via != viaManual && match && !shared && !c.Suspended
	if link {
		pre, err := points.ClaimPreview(ctx, tx, c.DBID, c.CustID, today)
		if err != nil {
			return nil, err
		}
		link = pre.Points <= threshold
	}
	method := "MANUAL"
	if match {
		method = "AUTO_PHONE"
	}
	status := "PENDING_VERIFICATION"
	var linkedAt *time.Time
	if link {
		status, linkedAt = "LINKED", &now
	}
	var id int64
	sp, err := tx.Begin(ctx)
	if err != nil {
		return nil, err
	}
	err = sp.QueryRow(ctx, `INSERT INTO membership_customer_mappings (public_id, membership_id, accurate_database_id,
		accurate_customer_id, customer_no_snapshot, status, match_method, submitted_at, linked_at, verified_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9) RETURNING id`, uuid.New(), m.MembershipID, c.DBID, c.CustID, c.No,
		status, method, now, linkedAt).Scan(&id)
	if err != nil {
		_ = sp.Rollback(ctx)
		if db.IsUniqueViolation(err, "mcm_customer_active_uq") {
			return &submitOut{result: resPending, conflict: true}, nil
		}
		return nil, err
	}
	if err := sp.Commit(ctx); err != nil {
		return nil, err
	}
	uid := m.UserID
	if err := history(ctx, tx, id, nil, status, "MEMBER", &uid, in.note, now); err != nil {
		return nil, err
	}
	if len(in.uploads) > 0 {
		if err := s.consumeUploads(ctx, tx, m, id, 1, in.uploads); err != nil {
			return nil, err
		}
	}
	if link {
		if err := s.afterLinked(ctx, tx, id, m.MembershipID, now); err != nil {
			return nil, err
		}
	} else if _, err := tx.Exec(ctx, `UPDATE member_users SET account_status = 'PENDING_VERIFICATION'
		WHERE id = $1 AND account_status = 'REGISTERED'`, m.UserID); err != nil {
		return nil, err
	}
	if err := admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "MEMBER", ActorID: &uid, Action: "customer_mapping.submit",
		EntityType: entityMapping, DBID: &c.DBID, After: map[string]any{"via": in.via, "status": status, "match_method": method}}); err != nil {
		return nil, err
	}
	res := resPending
	if link {
		res = resLinked
	}
	return &submitOut{result: res, mappingID: id}, nil
}

// afterLinked: akun menjadi VERIFIED saat mapping pertama terhubung (B3.3, dokumen 34 I4a-5), lalu klaim poin
// lewat mapping.reassign.
func (s *Service) afterLinked(ctx context.Context, tx pgx.Tx, mappingID, membershipID int64, now time.Time) error {
	if _, err := tx.Exec(ctx, `UPDATE member_users SET account_status = 'VERIFIED' WHERE id = (SELECT member_user_id
		FROM memberships WHERE id = $1) AND account_status IN ('REGISTERED', 'PENDING_VERIFICATION')`, membershipID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE memberships SET verified_at = coalesce(verified_at, $2) WHERE id = $1`, membershipID, now); err != nil {
		return err
	}
	return s.pts.QueueReassign(ctx, tx, mappingID, "CLAIM", now)
}

// ---- penyamaran (B4.3 butir 3) ----

// maskName: "Toko Makmur" → "Toko M•••ur". Kata pertama tetap bila ada lebih dari satu kata.
func maskName(n string) string {
	words := strings.Fields(n)
	for i, w := range words {
		if i == 0 && len(words) > 1 {
			continue
		}
		r := []rune(w)
		switch {
		case len(r) >= 5:
			words[i] = string(r[0]) + "•••" + string(r[len(r)-2:])
		case len(r) >= 2:
			words[i] = string(r[0]) + "•••"
		}
	}
	return strings.Join(words, " ")
}

// maskNo: "CUST-00125" → "CUS•••25".
func maskNo(n *string) string {
	if n == nil {
		return "•••"
	}
	r := []rune(*n)
	if len(r) <= 4 {
		return strings.Repeat("•", len(r))
	}
	keep := min(3, len(r)-4)
	return string(r[:keep]) + "•••" + string(r[len(r)-2:])
}

func validCustomerNo(v string) bool {
	n := utf8.RuneCountInString(v)
	return n >= 1 && n <= 60
}
