// Package integration mengelola akun dan database Accurate, sinkron dokumen, dan job-nya (tahap I-2;
// dokumen 17 §5, dokumen 20 §5–§6). Hanya paket accurate yang tahu bentuk data Accurate.
package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/integration/accurate"
	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/crypto"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/jobs"
	"egafood-membership/backend/internal/platform/opaque"
)

const entityDatabase = "accurate_database"

// ReturnIDLabel: label codec ID publik sales_returns (tabel tanpa public_id). Paket transactions memakai label yang
// sama agar ID di audit log dan di URL A-15 identik.
const ReturnIDLabel = "sales_returns"

type Service struct {
	pool      *pgxpool.Pool
	adm       *admin.Service
	ad        accurate.Adapter
	sealer    *crypto.Sealer
	jobs      *jobs.Client
	runIDs    *opaque.Codec // sync_runs tidak punya public_id
	errIDs    *opaque.Codec // sync_record_errors juga tidak
	retIDs    *opaque.Codec // sales_returns juga tidak (label ReturnIDLabel, dipakai juga paket transactions)
	stateKey  []byte
	adminBase string
	now       func() time.Time
	// MaxAttempts: percobaan job sinkron sebelum sync_runs FAILED (dokumen 20 §5.7).
	MaxAttempts int
	eval        Evaluator
}

// Evaluator: mesin poin (paket points). Sinkron hanya mengantrekan evaluasi; tidak pernah menulis ledger.
type Evaluator interface {
	Enqueue(ctx context.Context, tx pgx.Tx, reason string, doIDs ...int64) error
	// QueueBatch: points.evaluate_batch untuk DO database yang belum dievaluasi (tahap 2 aktivasi, I3a-16).
	QueueBatch(ctx context.Context, tx pgx.Tx, dbID int64) error
}

// SetEvaluator memasang mesin poin (I-3).
func (s *Service) SetEvaluator(e Evaluator) { s.eval = e }

func New(pool *pgxpool.Pool, adm *admin.Service, ad accurate.Adapter, cfg *config.Config) (*Service, error) {
	sealer, err := crypto.NewSealer(cfg.DataEncryptionKey)
	if err != nil {
		return nil, err
	}
	runIDs, err := opaque.New(cfg.DataEncryptionKey, "sync_runs")
	if err != nil {
		return nil, err
	}
	errIDs, err := opaque.New(cfg.DataEncryptionKey, "sync_record_errors")
	if err != nil {
		return nil, err
	}
	retIDs, err := opaque.New(cfg.DataEncryptionKey, ReturnIDLabel)
	if err != nil {
		return nil, err
	}
	s := &Service{pool: pool, adm: adm, ad: ad, sealer: sealer, adminBase: cfg.AdminWebBaseURL, runIDs: runIDs, errIDs: errIDs,
		retIDs: retIDs, stateKey: deriveKey(cfg.JWTSigningKey, "accurate-oauth-state"), now: time.Now, MaxAttempts: 5}
	if err := s.register(); err != nil {
		return nil, err
	}
	return s, nil
}

// SetJobs memasang client River (dibuat setelah Workers() tersedia).
func (s *Service) SetJobs(c *jobs.Client) { s.jobs = c }

// SetClock untuk uji.
func (s *Service) SetClock(now func() time.Time) { s.now = now }

func (s *Service) register() error {
	for t, e := range map[string]admin.Executor{
		"DATABASE_ACTIVATION":         activationExecutor{s},
		"DATABASE_DEACTIVATION":       deactivationExecutor{s},
		"DATABASE_RESYNC_RANGE":       resyncExecutor{s},
		"ACCURATE_ACCOUNT_DISCONNECT": disconnectExecutor{s},
	} {
		if err := s.adm.RegisterExecutor(t, e); err != nil {
			return err
		}
	}
	s.adm.RegisterEntityResolver(entityAccount, accountResolver)
	s.adm.RegisterEntityResolver(entityDatabase, func(ctx context.Context, q db.Q, ids []int64) (map[int64]uuid.UUID, error) {
		out := map[int64]uuid.UUID{}
		rs, err := q.Query(ctx, `SELECT id, public_id FROM accurate_databases WHERE id = ANY($1)`, ids)
		if err != nil {
			return nil, err
		}
		defer rs.Close()
		for rs.Next() {
			var id int64
			var pub uuid.UUID
			if err := rs.Scan(&id, &pub); err != nil {
				return nil, err
			}
			out[id] = pub
		}
		return out, rs.Err()
	})
	return nil
}

// ---- akun dan kredensial ----

type account struct {
	ID       int64
	PublicID uuid.UUID
	Status   string
	Access   string
	Refresh  string
	Expires  *time.Time
}

func tokenAAD(pub uuid.UUID) []byte   { return []byte("accurate-token:" + pub.String()) }
func sessionAAD(pub uuid.UUID) []byte { return []byte("accurate-session:" + pub.String()) }

func (s *Service) loadAccount(ctx context.Context, q db.Q, id int64, lock bool) (*account, error) {
	sql := `SELECT id, public_id, connection_status, access_token_enc, refresh_token_enc, token_expires_at
		FROM accurate_accounts WHERE id = $1`
	if lock {
		sql += ` FOR UPDATE`
	}
	a := &account{}
	var acc, ref []byte
	if err := q.QueryRow(ctx, sql, id).Scan(&a.ID, &a.PublicID, &a.Status, &acc, &ref, &a.Expires); err != nil {
		return nil, err
	}
	if acc != nil {
		b, err := s.sealer.Open(acc, tokenAAD(a.PublicID))
		if err != nil {
			return nil, fmt.Errorf("membuka token akun Accurate: %w", err)
		}
		a.Access = string(b)
	}
	if ref != nil {
		b, err := s.sealer.Open(ref, tokenAAD(a.PublicID))
		if err != nil {
			return nil, fmt.Errorf("membuka refresh token akun Accurate: %w", err)
		}
		a.Refresh = string(b)
	}
	return a, nil
}

func (s *Service) sealTokens(pub uuid.UUID, t accurate.Tokens) (acc, ref []byte, err error) {
	if acc, err = s.sealer.Seal([]byte(t.Access), tokenAAD(pub)); err != nil {
		return
	}
	ref, err = s.sealer.Seal([]byte(t.Refresh), tokenAAD(pub))
	return
}

// markAccountError: AUTH_ERROR / SCOPE_ERROR menghentikan semua sinkron akun (dokumen 20 §5.7).
func (s *Service) markAccountError(ctx context.Context, accountID int64, err error) {
	status := "AUTH_ERROR"
	if errors.Is(err, accurate.ErrScope) {
		status = "SCOPE_ERROR"
	}
	// Audit hanya saat status berubah, dengan public_id seperti entri akun lain (riwayat A-26 memfilter per akun).
	var pub uuid.UUID
	e := s.pool.QueryRow(ctx, `UPDATE accurate_accounts SET connection_status = $2, last_error_at = $3,
		last_error_code = $4 WHERE id = $1 AND connection_status <> $2 RETURNING public_id`, accountID, status, s.now(),
		accurate.Code(err)).Scan(&pub)
	if errors.Is(e, pgx.ErrNoRows) {
		return
	}
	if e != nil {
		slog.Error("gagal menandai akun Accurate", "err", e)
		return
	}
	_ = admin.Audit(ctx, s.pool, admin.AuditEntry{ActorType: "SYSTEM", Action: "accurate_account.error",
		EntityType: "accurate_account", EntityID: pub.String(), After: map[string]any{"status": status, "code": accurate.Code(err)}})
}

func encodeSession(s accurate.Session) []byte {
	b, _ := json.Marshal(s)
	return b
}

func decodeSession(b []byte) accurate.Session {
	var s accurate.Session
	_ = json.Unmarshal(b, &s)
	return s
}

// ---- database ----

type database struct {
	ID          int64
	PublicID    uuid.UUID
	AccountID   int64
	AccDBID     int64
	Alias       string
	Integration string
	Connection  string
	Discovery   string
	Session     accurate.Session
}

func (s *Service) loadDatabase(ctx context.Context, q db.Q, id int64) (*database, error) {
	d := &database{}
	var sess []byte
	err := q.QueryRow(ctx, `SELECT id, public_id, accurate_account_id, accurate_db_id, alias, integration_status,
		connection_status, discovery_status, session_enc FROM accurate_databases WHERE id = $1`, id).
		Scan(&d.ID, &d.PublicID, &d.AccountID, &d.AccDBID, &d.Alias, &d.Integration, &d.Connection, &d.Discovery, &sess)
	if err != nil {
		return nil, err
	}
	if sess != nil {
		b, err := s.sealer.Open(sess, sessionAAD(d.PublicID))
		if err == nil {
			d.Session = decodeSession(b)
		}
	}
	return d, nil
}

// conn menyiapkan koneksi database: token akun + sesi yang masih berlaku (CheckSession, lalu OpenDatabase
// bila perlu; dokumen 20 §5.2 langkah 2). Error sesi/lisensi mengubah connection_status database.
func (s *Service) conn(ctx context.Context, d *database) (accurate.Conn, *account, error) {
	acc, err := s.loadAccount(ctx, s.pool, d.AccountID, false)
	if err != nil {
		return accurate.Conn{}, nil, err
	}
	if acc.Status != "CONNECTED" {
		return accurate.Conn{}, acc, errAccountDisconnected
	}
	c := accurate.Conn{AccessToken: acc.Access, AccurateDBID: d.AccDBID, Session: d.Session}
	ok, err := s.ad.CheckSession(ctx, c)
	if err != nil {
		return c, acc, err
	}
	if ok {
		return c, acc, nil
	}
	sess, err := s.ad.OpenDatabase(ctx, acc.Access, d.AccDBID)
	if err != nil {
		s.setConnection(ctx, d, err)
		return c, acc, err
	}
	if err := s.saveSession(ctx, d, sess); err != nil {
		return c, acc, err
	}
	c.Session = sess
	return c, acc, nil
}

var errAccountDisconnected = errors.New("akun Accurate tidak terhubung")

func (s *Service) saveSession(ctx context.Context, d *database, sess accurate.Session) error {
	enc, err := s.sealer.Seal(encodeSession(sess), sessionAAD(d.PublicID))
	if err != nil {
		return err
	}
	host, err := s.sealer.Seal([]byte(sess.Host), sessionAAD(d.PublicID))
	if err != nil {
		return err
	}
	d.Session, d.Connection = sess, "CONNECTED"
	_, err = s.pool.Exec(ctx, `UPDATE accurate_databases SET session_enc = $2, host_enc = $3, session_checked_at = $4,
		connection_status = 'CONNECTED' WHERE id = $1`, d.ID, enc, host, s.now())
	return err
}

// setConnection mencatat kegagalan sesi atau lisensi pada database.
func (s *Service) setConnection(ctx context.Context, d *database, err error) {
	status := ""
	switch {
	case errors.Is(err, accurate.ErrSession):
		status = "SESSION_ERROR"
	case errors.Is(err, accurate.ErrLicense):
		status = "LICENSE_EXPIRED"
	default:
		return
	}
	d.Connection = status
	if _, e := s.pool.Exec(ctx, `UPDATE accurate_databases SET connection_status = $2, session_checked_at = $3,
		last_failed_sync_at = $3 WHERE id = $1`, d.ID, status, s.now()); e != nil {
		slog.Error("gagal menyimpan status koneksi database", "err", e)
	}
}

// insertJob memasukkan job dalam transaksi (bila tx tidak nil) agar job hanya ada jika perubahan data ter-commit.
func (s *Service) insertJob(ctx context.Context, tx pgx.Tx, args river.JobArgs, opts *river.InsertOpts) error {
	if s.jobs == nil {
		return errors.New("antrean job belum dipasang")
	}
	var err error
	if tx != nil {
		_, err = s.jobs.InsertTx(ctx, tx, args, opts)
	} else {
		_, err = s.jobs.Insert(ctx, args, opts)
	}
	return err
}
