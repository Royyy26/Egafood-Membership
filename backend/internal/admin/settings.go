package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/platform/phone"
)

// SettingDef: definisi satu kunci system_settings. Daftar kunci adalah kemampuan sistem (kode); NILAI-nya data
// bisnis yang diisi admin, tidak pernah oleh migrasi maupun kode (SK-10, dokumen 18 §6, dokumen 20 §7).
type SettingDef struct {
	Description string
	Required    bool // fitur pemakainya menolak berjalan bila kosong (SETTING_REQUIRED)
	validate    valueRule
}

// valueRule: tipe nilai satu kunci beserta batas teknisnya. Tipe dan batas ikut dikirim ke A-32 agar layar
// menampilkan input yang sesuai; validasi tetap di backend.
type valueRule struct {
	kind      string // integer | boolean | string
	min, max  *int64
	maxLength int
	check     func(raw json.RawMessage) (any, string)
}

// intRange menerima bilangan bulat dalam batas teknis yang wajar. Batas ini hanya menolak input yang jelas
// salah (mis. negatif); nilai bisnisnya tetap dipilih admin.
func intRange(min, max int64) valueRule {
	return valueRule{kind: "integer", min: &min, max: &max, check: func(raw json.RawMessage) (any, string) {
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		var n json.Number
		if err := dec.Decode(&n); err != nil {
			return nil, "MUST_BE_INTEGER"
		}
		v, err := n.Int64()
		if err != nil {
			return nil, "MUST_BE_INTEGER"
		}
		if v < min || v > max {
			return nil, "OUT_OF_RANGE"
		}
		return v, ""
	}}
}

var boolean = valueRule{kind: "boolean", check: func(raw json.RawMessage) (any, string) {
	var b bool
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, "MUST_BE_BOOLEAN"
	}
	return b, ""
}}

// text: format nomor belum ditentukan (dokumen 18 §6), jadi untuk sekarang hanya diperiksa sebagai teks
// tidak kosong; aturan formatnya ditambahkan bersama modul yang memakainya.
func text(maxLen int) valueRule {
	return valueRule{kind: "string", maxLength: maxLen, check: func(raw json.RawMessage) (any, string) {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, "MUST_BE_STRING"
		}
		s = strings.TrimSpace(s)
		if s == "" || utf8.RuneCountInString(s) > maxLen {
			return nil, "LENGTH"
		}
		return s, ""
	}}
}

// phoneID: nomor HP Indonesia, disimpan dalam bentuk E.164 (+62…).
var phoneID = valueRule{kind: "string", maxLength: 20, check: func(raw json.RawMessage) (any, string) {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, "MUST_BE_STRING"
	}
	p := phone.NormalizeID(s)
	if p == "" {
		return nil, "INVALID_FORMAT"
	}
	return p, ""
}}

const maxPoints = 1_000_000_000_000

func settingCatalog() map[string]SettingDef {
	return map[string]SettingDef{
		// dokumen 18 §6
		"mapping.document_due_days":                   {"Batas hari member mengirim dokumen mapping (RM-3)", true, intRange(1, 365)},
		"mapping.claim_approval_threshold_points":     {"Ambang poin klaim mapping yang butuh checker (RM-2)", true, intRange(0, maxPoints)},
		"mapping.shared_phone_max_customers":          {"Batas customer per nomor HP bersama (TD-26)", true, intRange(1, 1000)},
		"mapping.auto_link_enabled":                   {"Hubungkan customer otomatis bila cocok (OBD-25)", true, boolean},
		"points.adjustment_approval_threshold_points": {"Ambang adjustment poin yang butuh checker (OBD-23)", true, intRange(0, maxPoints)},
		"redemption.high_value_threshold_points":      {"Ambang penukaran bernilai tinggi (RX-5)", true, intRange(0, maxPoints)},
		"reward.low_stock_threshold":                  {"Batas stok reward menipis (RX-5)", true, intRange(0, 1_000_000)},
		"sync.last_update_overlap_minutes":            {"Tumpang tindih menit sinkron lastUpdate (A §4.6)", true, intRange(0, 1440)},
		"sync.reconcile_window_days":                  {"Jendela hari rekonsiliasi harian (A §4.9, TD-32)", true, intRange(1, 3650)},
		"overview.active_member_days":                 {"Definisi member aktif dalam hari (G-29, RO-2)", true, intRange(1, 3650)},
		"membership.number_format":                    {"Format nomor membership", true, text(60)},
		"redemption.number_format":                    {"Format nomor penukaran", true, text(60)},
		"otp.ttl_seconds":                             {"Masa berlaku OTP dalam detik (A §3.5)", true, intRange(30, 3600)},
		"otp.max_attempts":                            {"Batas salah kode OTP (A §3.5)", true, intRange(1, 20)},
		"otp.resend_cooldown_seconds":                 {"Jeda kirim ulang OTP dalam detik (A §3.5)", true, intRange(10, 3600)},
		// dokumen 34 (I-4a)
		"otp.lock_seconds":            {"Lama kunci setelah salah kode OTP melewati batas, dalam detik (RG-8)", true, intRange(60, 86400)},
		"otp.max_sends_per_hour":      {"Batas kirim OTP per nomor HP per jam (B3.2)", true, intRange(1, 100)},
		"mapping.lookup_max_per_hour": {"Batas pencarian akun pelanggan per member per jam (anti-enumerasi, B4.3)", true, intRange(1, 1000)},
		// dokumen 20 §7
		"sync.full_reconcile_window_days":   {"Jendela hari rekonsiliasi penuh (TD-32)", true, intRange(1, 3650)},
		"sync.full_reconcile_interval_days": {"Selang hari rekonsiliasi penuh", true, intRange(1, 365)},
		// dokumen 23 RAL-3
		"sync.min_interval_minutes":   {"Interval sinkron terpendek yang boleh dipilih admin, dalam menit (RAL-3)", true, intRange(1, 1440)},
		"points.expiry_reminder_days": {"Hari pengingat sebelum poin kedaluwarsa; hanya bila OBD-09 ≠ NONE", false, intRange(1, 365)},
		"uploads.ticket_ttl_minutes":  {"Masa berlaku tiket unggah dalam menit", true, intRange(1, 1440)},
		// dokumen 35 HD-7
		"unclaimed.deadline_warning_days": {"Batas hari peringatan batas klaim di Transaksi belum diklaim (HD-7)", false, intRange(1, 365)},
		// dokumen 37 I5-6 (rekomendasi OBD-32)
		"redemption.refund_grace_days": {"Masa tenggang hari untuk poin yang dikembalikan dari lot yang sudah kedaluwarsa (I5-6, OBD-32)", true, intRange(1, 3650)},
		// dokumen 44 I7-4, I7-5
		"reports.export_retention_days": {"Lama file ekspor laporan disimpan sebelum dihapus, dalam hari (I7-4)", true, intRange(1, 365)},
		"reports.export_max_rows":       {"Batas baris per file ekspor laporan (I7-5)", true, intRange(1, 1_000_000)},
		// dokumen 48 §10 V4-4
		"support.cs_phone": {"Nomor HP/WhatsApp layanan member, tampil di Bantuan aplikasi (V4-4)", false, phoneID},
		"support.cs_hours": {"Jam layanan member, mis. Senin–Jumat 08.00–17.00 (V4-4)", false, text(120)},
	}
}

type setting struct {
	Key         string          `json:"key"`
	Value       json.RawMessage `json:"value"`
	IsSet       bool            `json:"is_set"`
	Required    bool            `json:"required"`
	Description *string         `json:"description"`
	Type        string          `json:"type"`
	Min         *int64          `json:"min,omitempty"`
	Max         *int64          `json:"max,omitempty"`
	MaxLength   *int            `json:"max_length,omitempty"`
	UpdatedAt   *time.Time      `json:"updated_at"`
	UpdatedBy   *AdminRef       `json:"updated_by"`
}

func (s *Service) loadSettings(ctx context.Context, q db.Q, key *string) ([]setting, error) {
	rows, err := q.Query(ctx, `SELECT st.key, st.value, st.updated_at, au.public_id, au.name
		FROM system_settings st LEFT JOIN admin_users au ON au.id = st.updated_by_admin_id
		WHERE $1::text IS NULL OR st.key = $1`, key)
	if err != nil {
		return nil, err
	}
	stored := map[string]setting{}
	for rows.Next() {
		var x setting
		var by *uuid.UUID
		var byName *string
		var at time.Time
		if err := rows.Scan(&x.Key, &x.Value, &at, &by, &byName); err != nil {
			return nil, err
		}
		x.IsSet, x.UpdatedAt = true, &at
		if by != nil {
			x.UpdatedBy = &AdminRef{ID: *by, Name: *byName}
		}
		stored[x.Key] = x
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(s.settings))
	for k := range s.settings {
		if key == nil || *key == k {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	out := make([]setting, 0, len(keys))
	for _, k := range keys {
		def := s.settings[k]
		x, ok := stored[k]
		if !ok {
			x = setting{Key: k, Value: json.RawMessage("null")}
		}
		d := def.Description
		x.Description, x.Required = &d, def.Required
		x.Type, x.Min, x.Max = def.validate.kind, def.validate.min, def.validate.max
		if def.validate.maxLength > 0 {
			ml := def.validate.maxLength
			x.MaxLength = &ml
		}
		out = append(out, x)
	}
	return out, nil
}

func (s *Service) handleListSettings(w http.ResponseWriter, r *http.Request) error {
	out, err := s.loadSettings(r.Context(), s.pool, nil)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

func (s *Service) handlePutSetting(w http.ResponseWriter, r *http.Request) error {
	key := chi.URLParam(r, "key")
	def, ok := s.settings[key]
	if !ok {
		return httpx.ErrNotFound()
	}
	var in struct {
		Value json.RawMessage `json:"value"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if len(in.Value) == 0 || string(in.Value) == "null" {
		return httpx.Fields{"value": "REQUIRED"}.Err()
	}
	v, code := def.validate.check(in.Value)
	if code != "" {
		return httpx.Fields{"value": code}.Err()
	}
	value, err := json.Marshal(v)
	if err != nil {
		return err
	}
	p := PrincipalFrom(r.Context())
	ctx := r.Context()
	var out setting
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var before json.RawMessage
		err := tx.QueryRow(ctx, `SELECT value FROM system_settings WHERE key = $1 FOR UPDATE`, key).Scan(&before)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO system_settings (key, value, description, updated_at, updated_by_admin_id)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, description = EXCLUDED.description,
			  updated_at = EXCLUDED.updated_at, updated_by_admin_id = EXCLUDED.updated_by_admin_id`,
			key, value, def.Description, s.now(), p.AdminID); err != nil {
			return err
		}
		var beforeV any
		if before != nil {
			beforeV = map[string]json.RawMessage{"value": before}
		}
		t, actor := adminActor(p)
		if err := Audit(ctx, tx, AuditEntry{ActorType: t, ActorID: actor, Action: "setting.update",
			EntityType: "system_setting", EntityID: key, Before: beforeV,
			After: map[string]json.RawMessage{"value": value}}); err != nil {
			return err
		}
		list, err := s.loadSettings(ctx, tx, &key)
		if err != nil {
			return err
		}
		out = list[0]
		return nil
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// RequireSetting dipakai modul lain: kunci wajib yang kosong → 409 SETTING_REQUIRED dengan details.key.
func RequireSetting(ctx context.Context, q db.Q, key string, dst any) error {
	var raw json.RawMessage
	err := q.QueryRow(ctx, `SELECT value FROM system_settings WHERE key = $1`, key).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.E(409, "SETTING_REQUIRED", "konfigurasi belum diisi").With("key", key)
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, dst)
}

func (s *Service) handleReasonCodes(w http.ResponseWriter, r *http.Request) error {
	c := r.URL.Query().Get("context")
	switch c {
	case "MAPPING_REJECTION", "REDEMPTION_REJECTION", "MANUAL_ADJUSTMENT":
	default:
		return httpx.Fields{"context": "INVALID"}.Err()
	}
	rows, err := s.pool.Query(r.Context(), `SELECT code, label, requires_note FROM reason_codes
		WHERE context = $1 AND active ORDER BY sort_order, label`, c)
	if err != nil {
		return err
	}
	type reason struct {
		Code         string `json:"code"`
		Label        string `json:"label"`
		RequiresNote bool   `json:"requires_note"`
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (reason, error) {
		var x reason
		return x, row.Scan(&x.Code, &x.Label, &x.RequiresNote)
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}
