// Package admin: autentikasi admin + 2FA, RBAC, data scope, audit log, mesin approval, konfigurasi sistem,
// dan pengguna/role admin (tahap I-1, dokumen 17 §8 dan dokumen 19).
package admin

import (
	"crypto/hmac"
	"crypto/sha256"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"egafood-membership/backend/internal/catalog"
	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/crypto"
	"egafood-membership/backend/internal/platform/opaque"
)

type Service struct {
	pool      *pgxpool.Pool
	cfg       *config.Config
	cat       *catalog.Catalog
	sealer    *crypto.Sealer
	auditIDs  *opaque.Codec
	accessKey []byte
	chalKey   []byte
	now       func() time.Time

	executors map[string]Executor
	resolvers map[string]EntityResolver
	settings  map[string]SettingDef
}

func New(pool *pgxpool.Pool, cfg *config.Config, cat *catalog.Catalog) (*Service, error) {
	sealer, err := crypto.NewSealer(cfg.DataEncryptionKey)
	if err != nil {
		return nil, err
	}
	ids, err := opaque.New(cfg.DataEncryptionKey, "audit_logs")
	if err != nil {
		return nil, err
	}
	return &Service{
		pool:      pool,
		cfg:       cfg,
		cat:       cat,
		sealer:    sealer,
		auditIDs:  ids,
		accessKey: derive(cfg.JWTSigningKey, "admin-access"),
		chalKey:   derive(cfg.JWTSigningKey, "admin-challenge"),
		now:       time.Now,
		executors: map[string]Executor{},
		resolvers: map[string]EntityResolver{},
		settings:  settingCatalog(),
	}, nil
}

// derive memisahkan kunci token akses dan token tantangan, agar satu jenis tidak bisa dipakai sebagai yang lain.
func derive(master []byte, label string) []byte {
	m := hmac.New(sha256.New, master)
	m.Write([]byte(label))
	return m.Sum(nil)
}

// Pool dipakai perakit server untuk pemeriksaan kesiapan.
func (s *Service) Pool() *pgxpool.Pool { return s.pool }
