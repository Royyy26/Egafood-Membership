// Package rewards: katalog reward, penukaran poin, dan antrean redemption A-05 (Phase 1 §B8, EC-RD1–EC-RD10,
// hi-fi dokumen 09 dan 12, rencana I-5 dokumen 37). Poin dipotong dan dikembalikan lewat points.Wallet.
package rewards

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/members"
	"egafood-membership/backend/internal/platform/blob"
	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/platform/opaque"
	"egafood-membership/backend/internal/points"
)

const (
	entityRedemption = "redemption"
	entityReward     = "reward"
	entityCategory   = "reward_category"
)

// imageStore: penyimpanan gambar reward (disk di dev/staging, I4-4; penyimpanan objek setelah OBD-40).
type imageStore interface {
	Write(key string, data []byte) error
	Open(key string) (io.ReadSeekCloser, error)
	Delete(key string) error
}

// Status yang masih berjalan (RR-2 "Sedang berjalan") dan yang sudah final.
var (
	ongoing = []string{"REQUESTED", "APPROVED", "PROCESSING", "SHIPPED"}
	done    = []string{"COMPLETED", "REJECTED", "CANCELLED"}
)

type Service struct {
	pool    *pgxpool.Pool
	adm     *admin.Service
	mem     *members.Service
	pts     *points.Service
	cursors *opaque.Codec
	store   imageStore
	imgBase string // alamat dasar gambar publik, berakhiran "/"
	now     func() time.Time
}

func New(pool *pgxpool.Pool, adm *admin.Service, mem *members.Service, pts *points.Service, cfg *config.Config) (*Service, error) {
	c, err := opaque.New(cfg.DataEncryptionKey, "reward_cursor")
	if err != nil {
		return nil, err
	}
	s := &Service{pool: pool, adm: adm, mem: mem, pts: pts, cursors: c, now: time.Now}
	if cfg.BlobDir != "" {
		d, err := blob.NewDisk(cfg.BlobDir, cfg.BlobBaseURL, cfg.JWTSigningKey)
		if err != nil {
			return nil, err
		}
		s.store = d
		// Gambar publik dilayani API di /reward-images, satu tingkat di atas alamat blob (BLOB_BASE_URL = <api>/api/v1/blob).
		if u, err := url.Parse(cfg.BlobBaseURL); err == nil && u.Host != "" {
			u.Path = strings.TrimRight(path.Dir(u.Path), "/") + "/reward-images/"
			s.imgBase = u.String()
		}
	}
	adm.RegisterEntityResolver(entityRedemption, func(ctx context.Context, q db.Q, ids []int64) (map[int64]uuid.UUID, error) {
		rows, err := q.Query(ctx, `SELECT id, public_id FROM redemptions WHERE id = ANY($1)`, ids)
		if err != nil {
			return nil, err
		}
		out := map[int64]uuid.UUID{}
		for rows.Next() {
			var id int64
			var pub uuid.UUID
			if err := rows.Scan(&id, &pub); err != nil {
				return nil, err
			}
			out[id] = pub
		}
		return out, rows.Err()
	})
	return s, nil
}

// SetClock dipakai uji.
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// SetImages dipakai uji.
func (s *Service) SetImages(st imageStore, base string) { s.store, s.imgBase = st, base }

// imageURL: alamat tetap gambar reward (I5-3); nil bila tidak ada gambar atau penyimpanan belum diatur.
func (s *Service) imageURL(key *string) *string {
	if key == nil || s.imgBase == "" {
		return nil
	}
	u := s.imgBase + strings.TrimPrefix(*key, imagePrefix)
	return &u
}

func (s *Service) Mount(r chi.Router) {
	w := httpx.Wrap
	r.Group(func(r chi.Router) {
		r.Use(s.mem.Authenticate)
		r.Get("/rewards/categories", w(s.handleCategories))
		r.Get("/rewards", w(s.handleCatalog))
		r.Get("/rewards/redemptions", w(s.handleMyRedemptions))
		r.Get("/rewards/redemptions/{redemption_id}", w(s.handleMyRedemption))
		r.Post("/rewards/redemptions/{redemption_id}/cancel", w(s.handleCancel))
		r.Post("/rewards/redeem", w(s.handleRedeem))
		r.Get("/rewards/{reward_id}", w(s.handleReward))
		r.Get("/membership/points", w(s.handlePoints))
	})
	r.Get("/reward-images/{name}", w(s.handlePublicImage))
	r.Group(func(r chi.Router) {
		r.Use(s.adm.Authenticate)
		content := admin.RequireAny("rewards:edit", "rewards:edit_content")
		r.With(admin.Require("rewards:view")).Get("/admin/reward-categories", w(s.handleCategoryList))
		r.With(admin.Require("rewards:edit")).Post("/admin/reward-categories", w(s.handleCategoryCreate))
		r.With(admin.Require("rewards:edit")).Post("/admin/reward-categories/reorder", w(s.handleCategoryReorder))
		r.With(admin.Require("rewards:edit")).Patch("/admin/reward-categories/{category_id}", w(s.handleCategoryUpdate))
		r.With(admin.Require("rewards:view")).Get("/admin/rewards", w(s.handleRewardList))
		r.With(admin.Require("rewards:edit")).Post("/admin/rewards", w(s.handleRewardCreate))
		r.With(admin.Require("rewards:view")).Get("/admin/rewards/{reward_id}", w(s.handleRewardGet))
		r.With(content).Patch("/admin/rewards/{reward_id}", w(s.handleRewardUpdate))
		r.With(admin.Require("rewards:edit")).Delete("/admin/rewards/{reward_id}", w(s.handleRewardDelete))
		r.With(admin.Require("reward_stock:edit")).Post("/admin/rewards/{reward_id}/stock-adjustments", w(s.handleStockAdjust))
		r.With(admin.Require("rewards:view")).Get("/admin/rewards/{reward_id}/image", w(s.handleAdminImage))
		r.With(content).Put("/admin/rewards/{reward_id}/image", w(s.handleImagePut))
		r.With(content).Delete("/admin/rewards/{reward_id}/image", w(s.handleImageDelete))
		r.With(admin.Require("redemptions:view")).Get("/admin/redemptions", w(s.handleAdminList))
		r.With(admin.Require("redemptions:approve")).Post("/admin/redemptions/approve-batch", w(s.handleApproveBatch))
		r.With(admin.Require("redemptions:view")).Get("/admin/redemptions/{redemption_id}", w(s.handleAdminGet))
		r.With(admin.Require("redemptions:approve")).Post("/admin/redemptions/{redemption_id}/approve", w(s.handleApprove))
		r.With(admin.Require("redemptions:approve")).Post("/admin/redemptions/{redemption_id}/reject", w(s.handleReject))
		r.With(admin.Require("redemptions:fulfil")).Post("/admin/redemptions/{redemption_id}/process", w(s.handleProcess))
		r.With(admin.Require("redemptions:fulfil")).Post("/admin/redemptions/{redemption_id}/ship", w(s.handleShip))
		r.With(admin.Require("redemptions:fulfil")).Post("/admin/redemptions/{redemption_id}/complete", w(s.handleComplete))
	})
}

// ---- pembantu bersama ----

// optSetting: kunci konfigurasi yang boleh kosong (nil bila belum diisi).
func optSetting(ctx context.Context, q db.Q, key string) (*int64, error) {
	var v int64
	err := admin.RequireSetting(ctx, q, key, &v)
	var he *httpx.Error
	if errors.As(err, &he) && he.Code == "SETTING_REQUIRED" {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// history: satu baris riwayat status (append-only).
func history(ctx context.Context, tx pgx.Tx, id int64, from *string, to, actorType string, actor *int64, note *string, at time.Time) error {
	_, err := tx.Exec(ctx, `INSERT INTO redemption_status_history (redemption_id, from_status, to_status, actor_type, actor_id,
		note, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`, id, from, to, actorType, actor, note, at)
	return err
}

// outbox: event untuk notifikasi member (I5-10). Pengirimnya dibangun di I-6.
func outbox(ctx context.Context, tx pgx.Tx, event string, id int64, payload map[string]any, at time.Time) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO outbox_events (event_type, aggregate_type, aggregate_id, payload, created_at)
		VALUES ($1, 'redemption', $2, $3, $4)`, event, id, b, at)
	return err
}

// stockMove: ubah stok reward yang sudah dikunci dan catat pergerakannya.
func stockMove(ctx context.Context, tx pgx.Tx, rewardID int64, change int, reason string, redemptionID int64,
	adminID *int64, at time.Time) error {
	var after int
	if err := tx.QueryRow(ctx, `UPDATE rewards SET stock = stock + $2 WHERE id = $1 RETURNING stock`, rewardID, change).
		Scan(&after); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `INSERT INTO reward_stock_movements (reward_id, change, stock_after, reason, redemption_id,
		admin_user_id, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`, rewardID, change, after, reason, redemptionID, adminID, at)
	return err
}

// refund mengembalikan poin satu penukaran lewat dompet yang sudah dibuka (I5-6).
func refund(ctx context.Context, tx pgx.Tx, wl *points.Wallet, id int64) (int64, error) {
	grace, err := optSetting(ctx, tx, "redemption.refund_grace_days")
	if err != nil {
		return 0, err
	}
	n, err := wl.Refund(ctx, id, refundKey(id), grace)
	if errors.Is(err, points.ErrNoRefundGrace) {
		return 0, httpx.E(409, "SETTING_REQUIRED", "lama tenggang pengembalian poin belum diisi").
			With("key", "redemption.refund_grace_days")
	}
	if err != nil {
		return 0, err
	}
	return n, wl.Close(ctx)
}

func redeemKey(id int64) string { return "REDEMPTION:" + itoa(id) }
func refundKey(id int64) string { return "REDEMPTION:" + itoa(id) + ":REFUND" }

func itoa(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func strp(s string) *string { return &s }

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
