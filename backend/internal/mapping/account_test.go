package mapping

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Hapus akun (dokumen 49 P-4, HA-1–HA-6): OTP nomor sendiri, ditahan saat ada penukaran berjalan, poin hangus lewat
// ledger FORFEITURE, mapping dilepas, data pribadi dianonimkan, sesi dicabut, nomor bisa mendaftar lagi.
func TestDeactivateAccount(t *testing.T) {
	e := newEnv(t)
	e.database("A", "ACTIVE")
	m := e.member()
	e.customer("A", cust{name: "Toko Makmur Jaya", mobile: &m.phone})
	e.customer("A", cust{name: "Warung Sentosa", wa: &m.phone, suspended: true})
	r := e.do("POST", "/membership/link-customer/phone-candidates", m.token, nil)
	e.expect(r, 200, "")
	ids := []string{}
	for _, c := range r.list() {
		ids = append(ids, c.(map[string]any)["candidate_id"].(string))
	}
	r = e.do("POST", "/membership/link-customer/phone", m.token, map[string]any{"candidate_ids": ids})
	e.expect(r, 200, "")
	links := map[string]string{}
	for _, x := range r.list() {
		lr := x.(map[string]any)
		links[lr["result"].(string)] = lr["link"].(map[string]any)["id"].(string)
	}
	ms := e.one(`SELECT id FROM memberships WHERE member_user_id = $1`, m.userID)
	_, err := e.pool.Exec(e.ctx, `UPDATE memberships SET address = 'Jl. Uji 1', pic_name = 'PIC Uji' WHERE id = $1`, ms)
	e.must(err)

	// 12 poin siap ditukar dalam dua lot.
	for i, pts := range []int64{5, 7} {
		var lid int64
		e.must(e.pool.QueryRow(e.ctx, `INSERT INTO point_ledger (ledger_uid, membership_id, entry_type, bucket, points,
			bucket_balance_before, bucket_balance_after, source_type, idempotency_key, created_by_type, created_by_id)
			VALUES ($1, $2, 'ADJUSTMENT', 'AVAILABLE', $3, $4, $5, 'MANUAL_ADJUSTMENT', $6, 'ADMIN', $7) RETURNING id`,
			uuid.New(), ms, pts, int64(i)*5, int64(i)*5+pts, uniq("uji-forfeit-"), e.adminID).Scan(&lid))
		_, err := e.pool.Exec(e.ctx, `INSERT INTO point_lots (membership_id, source_ledger_id, original_points,
			remaining_points, earned_at) VALUES ($1, $2, $3, $3, now())`, ms, lid, pts)
		e.must(err)
	}
	_, err = e.pool.Exec(e.ctx, `INSERT INTO point_balances (membership_id, available) VALUES ($1, 12)
		ON CONFLICT (membership_id, point_type) DO UPDATE SET available = 12`, ms)
	e.must(err)

	// Penukaran berjalan menahan penghapusan.
	var reward int64
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO rewards (public_id, name, required_points) VALUES ($1, 'Hadiah uji', 3)
		RETURNING id`, uuid.New()).Scan(&reward))
	var red int64
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO redemptions (public_id, redemption_number, membership_id, reward_id,
		points_used, reward_snapshot, shipping_address_snapshot, idempotency_key)
		VALUES ($1, $2, $3, $4, 3, '{}', '{"line": "Jl. Uji 1"}', $5) RETURNING id`,
		uuid.New(), uniq("RDM-UJI-"), ms, reward, uniq("idem-")).Scan(&red))

	p := e.do("GET", "/account/deactivation-preview", m.token, nil)
	e.expect(p, 200, "")
	d := p.data()
	if d["available_points"] != 12.0 || d["linked_accounts_count"] != 1.0 || d["active_redemptions_count"] != 1.0 ||
		d["can_deactivate"] != false {
		t.Fatalf("pratinjau %s", p.Raw)
	}

	otp := func(phone, purpose string) string {
		t.Helper()
		// Lewati jeda kirim ulang dan batas per jam untuk uji.
		_, err := e.pool.Exec(e.ctx, `UPDATE otp_requests SET created_at = created_at - interval '2 hours'
			WHERE phone_e164 = $1`, phone)
		e.must(err)
		r := e.do("POST", "/auth/send-otp", "", map[string]any{"phone_e164": phone, "purpose": purpose})
		e.expect(r, 202, "")
		r = e.do("POST", "/auth/verify-otp", "", map[string]any{"otp_request_id": r.data()["otp_request_id"],
			"code": e.sent.codes[phone]})
		e.expect(r, 200, "")
		return r.data()["otp_token"].(string)
	}
	del := func(tok string, ack bool) resp {
		return e.do("POST", "/account/deactivate", m.token, map[string]any{"otp_token": tok, "acknowledged": ack})
	}
	e.expectField(e.do("POST", "/auth/send-otp", "", map[string]any{"phone_e164": m.phone, "purpose": "CHANGE_PHONE"}),
		"purpose", "NOT_AVAILABLE")
	e.expectField(del("x", false), "acknowledged", "REQUIRED")
	e.expect(del(otp(newPhone(), "DELETE_ACCOUNT"), true), 400, "OTP_TOKEN_INVALID") // nomor lain
	e.expect(del(otp(m.phone, "AUTH"), true), 400, "OTP_TOKEN_INVALID")              // tujuan lain
	r = del(otp(m.phone, "DELETE_ACCOUNT"), true)
	e.expect(r, 409, "STATE_CONFLICT")
	if r.detail("reason") != "ACTIVE_REDEMPTION" {
		t.Fatalf("alasan %s", r.Raw)
	}
	if e.one(`SELECT available FROM point_balances WHERE membership_id = $1`, ms) != 12 {
		t.Fatal("poin berubah walau penghapusan ditolak")
	}
	_, err = e.pool.Exec(e.ctx, `UPDATE redemptions SET status = 'COMPLETED', completed_at = now() WHERE id = $1`, red)
	e.must(err)

	// Foto bukti klaim ikut dihapus.
	key := "evidence/" + strings.ReplaceAll(uuid.NewString(), "-", "")
	e.must(e.s.disk.Write(key, []byte("foto")))
	_, err = e.pool.Exec(e.ctx, `INSERT INTO mapping_evidence (mapping_id, object_key, content_type, size_bytes,
		uploaded_by_type, uploaded_by_id) SELECT id, $2, 'image/png', 4, 'MEMBER', $3 FROM membership_customer_mappings
		WHERE public_id = $1`, links["PENDING"], key, m.userID)
	e.must(err)

	e.expect(del(otp(m.phone, "DELETE_ACCOUNT"), true), 204, "")

	if got := e.text(`SELECT concat_ws('|', name, phone_e164, coalesce(password_hash, '-'), account_status,
		(anonymized_at IS NOT NULL)::text) FROM member_users WHERE id = $1`, m.userID); got != "Akun dihapus||-|INACTIVE|true" {
		t.Fatalf("member_users %q", got)
	}
	if e.one(`SELECT count(*) FROM memberships WHERE id = $1 AND (address IS NOT NULL OR pic_name IS NOT NULL
		OR company_name IS NOT NULL)`, ms) != 0 {
		t.Fatal("data usaha belum dikosongkan")
	}
	if e.one(`SELECT count(*) FROM redemptions WHERE id = $1 AND shipping_address_snapshot IS NULL`, red) != 1 {
		t.Fatal("alamat kirim belum dikosongkan")
	}
	if e.mappingStatus(links["LINKED"]) != "UNLINKED" || e.mappingStatus(links["PENDING"]) != "UNLINKED" {
		t.Fatal("mapping belum dilepas")
	}
	if e.reassignJobs(links["LINKED"], "RELEASE") != 1 || e.reassignJobs(links["PENDING"], "RELEASE") != 0 {
		t.Fatal("RELEASE harap hanya untuk mapping terhubung")
	}
	if e.one(`SELECT count(*) FROM point_ledger WHERE membership_id = $1 AND entry_type = 'FORFEITURE'
		AND source_type = 'ACCOUNT_DELETION' AND points = -12 AND bucket_balance_after = 0`, ms) != 1 {
		t.Fatal("ledger FORFEITURE tidak tercatat")
	}
	if e.one(`SELECT available + (SELECT COALESCE(sum(remaining_points), 0) FROM point_lots WHERE membership_id = $1)
		FROM point_balances WHERE membership_id = $1`, ms) != 0 {
		t.Fatal("saldo atau lot belum 0")
	}
	if e.one(`SELECT count(*) FROM member_sessions WHERE member_user_id = $1 AND revoked_at IS NULL`, m.userID) != 0 {
		t.Fatal("sesi belum dicabut")
	}
	if ok, _ := e.s.store.Exists(key); ok {
		t.Fatal("foto bukti klaim belum dihapus")
	}
	if e.one(`SELECT count(*) FROM audit_logs WHERE action = 'member.account_delete' AND actor_id = $1`, m.userID) != 1 {
		t.Fatal("audit log tidak tercatat")
	}
	e.expect(e.do("GET", "/account/deactivation-preview", m.token, nil), 401, "")

	// HA-6: nomor yang sama bisa mendaftar lagi sebagai akun baru.
	r = e.do("POST", "/auth/register", "", map[string]any{"otp_token": otp(m.phone, "AUTH"),
		"device": map[string]any{"device_id": uniq("perangkat-"), "platform": "ANDROID"}, "name": "Budi Baru",
		"password": "kata sandi uji 2", "consents": map[string]any{"tnc_version": "v1", "privacy_version": "v1",
			"marketing_opt_in": false}})
	e.expect(r, 201, "")
}
