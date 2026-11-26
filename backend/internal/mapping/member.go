package mapping

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/members"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

// Link: MemberCustomerLink kontrak. Konflik dan HP bersama tampil PENDING_VERIFICATION (RG-7).
type Link struct {
	ID                  uuid.UUID        `json:"id"`
	Company             admin.CompanyRef `json:"company"`
	CustomerNo          *string          `json:"customer_no"`
	CustomerName        *string          `json:"customer_name"`
	Status              string           `json:"status"`
	SubmittedAt         time.Time        `json:"submitted_at"`
	LinkedAt            *time.Time       `json:"linked_at"`
	DocumentRequest     *documentRequest `json:"document_request"`
	RejectedReasonLabel *string          `json:"rejected_reason_label"`
	internalID          int64
}

type documentRequest struct {
	Message string    `json:"message"`
	DueAt   time.Time `json:"due_at"`
}

// memberLinks: mapping milik member. Sebelum terhubung nama customer disamarkan; No. Pelanggan hanya tampil bila
// terhubung atau diketik member sendiri (jalur No. Pelanggan / manual, match_method MANUAL).
func memberLinks(ctx context.Context, q db.Q, membershipID int64, cond string, args ...any) ([]*Link, error) {
	rows, err := q.Query(ctx, `SELECT m.id, m.public_id, db.public_id, db.alias, m.customer_no_snapshot, c.name, m.status,
		  m.match_method, m.submitted_at, m.linked_at, m.document_request_note, m.document_due_at, rc.label
		FROM membership_customer_mappings m
		JOIN accurate_databases db ON db.id = m.accurate_database_id
		LEFT JOIN accurate_customers c ON c.accurate_database_id = m.accurate_database_id AND c.accurate_customer_id = m.accurate_customer_id
		LEFT JOIN reason_codes rc ON rc.id = m.rejected_reason_code_id
		WHERE m.membership_id = $1 `+cond+` ORDER BY m.submitted_at DESC, m.id DESC`, append([]any{membershipID}, args...)...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (*Link, error) {
		l := &Link{}
		var no, name, note *string
		var method string
		var due *time.Time
		if err := r.Scan(&l.internalID, &l.ID, &l.Company.DatabaseID, &l.Company.Name, &no, &name, &l.Status, &method,
			&l.SubmittedAt, &l.LinkedAt, &note, &due, &l.RejectedReasonLabel); err != nil {
			return nil, err
		}
		linked := l.Status == "LINKED" || l.Status == "SUSPENDED" || l.Status == "UNLINKED"
		if linked || method == "MANUAL" {
			l.CustomerNo = no
		} else {
			l.CustomerNo = strp(maskNo(no))
		}
		if name != nil {
			if linked {
				l.CustomerName = name
			} else {
				l.CustomerName = strp(maskName(*name))
			}
		}
		if l.Status == "WAITING_MEMBER_DOCUMENT" && note != nil && due != nil {
			l.DocumentRequest = &documentRequest{Message: *note, DueAt: due.UTC()}
		}
		if l.Status != "REJECTED" {
			l.RejectedReasonLabel = nil
		}
		l.SubmittedAt = l.SubmittedAt.UTC()
		return l, nil
	})
}

func (s *Service) linkByID(ctx context.Context, q db.Q, m *members.Member, id int64) (*Link, error) {
	ls, err := memberLinks(ctx, q, m.MembershipID, `AND m.id = $2`, id)
	if err != nil || len(ls) == 0 {
		return nil, err
	}
	return ls[0], nil
}

func (s *Service) handleMemberList(w http.ResponseWriter, r *http.Request) error {
	ls, err := memberLinks(r.Context(), s.pool, members.MemberFrom(r.Context()).MembershipID, "")
	if err != nil {
		return err
	}
	httpx.Data(w, 200, ls, nil)
	return nil
}

func (s *Service) linkParam(ctx context.Context, q db.Q, r *http.Request, lock bool) (*Link, error) {
	pub, err := uuid.Parse(chi.URLParam(r, "link_id"))
	if err != nil {
		return nil, httpx.ErrNotFound()
	}
	m := members.MemberFrom(ctx)
	if lock {
		if _, err := q.Exec(ctx, `SELECT 1 FROM membership_customer_mappings WHERE public_id = $1 FOR UPDATE`, pub); err != nil {
			return nil, err
		}
	}
	ls, err := memberLinks(ctx, q, m.MembershipID, `AND m.public_id = $2`, pub)
	if err != nil {
		return nil, err
	}
	if len(ls) == 0 {
		return nil, httpx.ErrNotFound()
	}
	return ls[0], nil
}

func (s *Service) handleMemberGet(w http.ResponseWriter, r *http.Request) error {
	l, err := s.linkParam(r.Context(), s.pool, r, false)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, l, nil)
	return nil
}

// ---- Jalur A: HP terverifikasi (M-08) ----

type candidateClaims struct {
	Row int64 `json:"c"`
	Exp int64 `json:"e"`
}

func (s *Service) candidateAAD(m *members.Member) []byte {
	return []byte("candidate:" + m.PublicID.String())
}

func (s *Service) handlePhoneCandidates(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	if err := s.lookupAllowed(ctx, m); err != nil {
		return err
	}
	rows, err := s.pool.Query(ctx, `SELECT `+customerCols+customerFrom+`WHERE db.integration_status = 'ACTIVE'
		AND NOT c.deleted_in_source AND (c.mobile_phone_e164 = $1 OR c.whatsapp_no_e164 = $1)
		AND NOT EXISTS (SELECT 1 FROM membership_customer_mappings x WHERE x.membership_id = $2
		  AND x.accurate_database_id = c.accurate_database_id AND x.accurate_customer_id = c.accurate_customer_id
		  AND x.status IN ('PENDING_VERIFICATION','WAITING_MEMBER_DOCUMENT','LINKED','SUSPENDED'))
		AND NOT EXISTS (SELECT 1 FROM excluded_customers e WHERE e.accurate_database_id = c.accurate_database_id
		  AND e.accurate_customer_id = c.accurate_customer_id AND e.effective_from <= $3 AND (e.effective_to IS NULL OR e.effective_to > $3))
		ORDER BY db.alias, c.name, c.id LIMIT 20`, m.Phone, m.MembershipID, dateOf(s.now()))
	if err != nil {
		return err
	}
	cs, err := collectCustomers(rows)
	if err != nil {
		return err
	}
	type candidate struct {
		ID       string           `json:"candidate_id"`
		Company  admin.CompanyRef `json:"company"`
		Name     string           `json:"customer_name"`
		NoMasked string           `json:"customer_no_masked"`
	}
	exp := s.now().Add(s.cfg.MemberCandidateTTL).Unix()
	out := make([]candidate, 0, len(cs))
	for _, c := range cs {
		sealed, err := s.sealer.Seal(jsonOf(candidateClaims{Row: c.RowID, Exp: exp}), s.candidateAAD(m))
		if err != nil {
			return err
		}
		out = append(out, candidate{ID: base64.RawURLEncoding.EncodeToString(sealed),
			Company: admin.CompanyRef{DatabaseID: c.DBPublic, Name: c.DBName}, Name: maskName(c.Name), NoMasked: maskNo(c.No)})
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

func (s *Service) openCandidate(m *members.Member, id string) (int64, bool) {
	raw, err := base64.RawURLEncoding.DecodeString(id)
	if err != nil {
		return 0, false
	}
	plain, err := s.sealer.Open(raw, s.candidateAAD(m))
	if err != nil {
		return 0, false
	}
	var c candidateClaims
	if json.Unmarshal(plain, &c) != nil || c.Exp < s.now().Unix() {
		return 0, false
	}
	return c.Row, true
}

type linkResult struct {
	Result  string             `json:"result"`
	Link    *Link              `json:"link"`
	Choices []admin.CompanyRef `json:"database_choices,omitempty"`
}

func (s *Service) result(ctx context.Context, q db.Q, m *members.Member, o *submitOut) (*linkResult, error) {
	lr := &linkResult{Result: o.result}
	if o.mappingID != 0 {
		l, err := s.linkByID(ctx, q, m, o.mappingID)
		if err != nil {
			return nil, err
		}
		lr.Link = l
	}
	return lr, nil
}

func (s *Service) handleLinkByPhone(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		IDs []string `json:"candidate_ids"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	if len(in.IDs) < 1 || len(in.IDs) > 20 {
		return httpx.Fields{"candidate_ids": "COUNT"}.Err()
	}
	seen := map[int64]bool{}
	var rowsIDs []int64
	for i, id := range in.IDs {
		row, ok := s.openCandidate(m, id)
		if !ok {
			return httpx.Fields{"candidate_ids." + strconv.Itoa(i): "INVALID"}.Err()
		}
		if !seen[row] {
			seen[row] = true
			rowsIDs = append(rowsIDs, row)
		}
	}
	out := make([]*linkResult, 0, len(rowsIDs))
	for _, row := range rowsIDs {
		var lr *linkResult
		err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
			c, err := scanCustomer(tx.QueryRow(ctx, `SELECT `+customerCols+customerFrom+`WHERE c.id = $1`, row))
			if err != nil {
				return err
			}
			if !c.phoneMatch(m.Phone) { // HP customer berubah sejak kandidat dibuat
				lr = &linkResult{Result: resNotFound}
				return nil
			}
			o, err := s.submit(ctx, tx, m, c, submitIn{via: viaPhone})
			if err != nil {
				return err
			}
			lr, err = s.result(ctx, tx, m, o)
			return err
		})
		if err != nil {
			return err
		}
		out = append(out, lr)
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// ---- Jalur B: No. Pelanggan (M-07b) ----

func (s *Service) handleLinkByCustomerNo(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		No   string  `json:"customer_no"`
		DBID *string `json:"database_id"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	no := strings.TrimSpace(in.No)
	f := httpx.Fields{}
	if !validCustomerNo(no) {
		f.Add("customer_no", "LENGTH")
	}
	var dbPub *uuid.UUID
	if in.DBID != nil {
		u, err := uuid.Parse(*in.DBID)
		if err != nil {
			f.Add("database_id", "INVALID")
		}
		dbPub = &u
	}
	if err := f.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	if err := s.lookupAllowed(ctx, m); err != nil {
		return err
	}
	var out *linkResult
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+customerCols+customerFrom+`WHERE db.integration_status = 'ACTIVE'
			AND NOT c.deleted_in_source AND upper(btrim(c.customer_no)) = upper($1)
			AND ($2::uuid IS NULL OR db.public_id = $2) ORDER BY db.alias, c.id`, no, dbPub)
		if err != nil {
			return err
		}
		cs, err := collectCustomers(rows)
		if err != nil {
			return err
		}
		switch {
		case len(cs) == 0:
			out = &linkResult{Result: resNotFound}
			return nil
		case len(cs) > 1:
			// EC-C2: nomor sama di beberapa perusahaan → member memilih perusahaan.
			out = &linkResult{Result: "NEEDS_DATABASE_CHOICE"}
			seenDB := map[int64]bool{}
			for _, c := range cs {
				if !seenDB[c.DBID] {
					seenDB[c.DBID] = true
					out.Choices = append(out.Choices, admin.CompanyRef{DatabaseID: c.DBPublic, Name: c.DBName})
				}
			}
			if len(out.Choices) > 1 {
				return nil
			}
			out = &linkResult{Result: resNotFound} // nomor ganda dalam satu database: tidak bisa dipastikan
			return nil
		}
		o, err := s.submit(ctx, tx, m, cs[0], submitIn{via: viaNumber})
		if err != nil {
			return err
		}
		out, err = s.result(ctx, tx, m, o)
		return err
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// ---- Jalur C: verifikasi manual dengan foto (M-07c, RG-9) ----

func uploadIDs(f httpx.Fields, ids []string) []uuid.UUID {
	if len(ids) < 1 || len(ids) > 3 {
		f.Add("upload_ids", "COUNT")
		return nil
	}
	out := make([]uuid.UUID, 0, len(ids))
	seen := map[uuid.UUID]bool{}
	for i, v := range ids {
		u, err := uuid.Parse(v)
		if err != nil || seen[u] {
			f.Add("upload_ids."+strconv.Itoa(i), "INVALID")
			continue
		}
		seen[u] = true
		out = append(out, u)
	}
	return out
}

// handleCompanies: perusahaan (database Accurate aktif) untuk pilihan di M-07c (keputusan I4b-2, dokumen 36). Hanya
// ID publik dan alias; database nonaktif tidak tampil karena pengajuan ke database itu pasti ditolak.
func (s *Service) handleCompanies(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.pool.Query(r.Context(), `SELECT public_id, alias FROM accurate_databases
		WHERE integration_status = 'ACTIVE' ORDER BY alias, id`)
	if err != nil {
		return err
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (admin.CompanyRef, error) {
		var c admin.CompanyRef
		return c, row.Scan(&c.DatabaseID, &c.Name)
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

func (s *Service) handleManualRequest(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		DBID    string   `json:"database_id"`
		No      *string  `json:"customer_no"`
		Note    *string  `json:"note"`
		Uploads []string `json:"upload_ids"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	f := httpx.Fields{}
	dbPub, err := uuid.Parse(in.DBID)
	if err != nil {
		f.Add("database_id", "INVALID")
	}
	no := trimmed(in.No)
	// I4a-4 (dokumen 34): skema mewajibkan customer pada setiap mapping, jadi No. Pelanggan wajib sampai ada desain
	// pengajuan tanpa customer (admin memilih customer di A-03).
	if no == "" {
		f.Add("customer_no", "REQUIRED")
	} else if !validCustomerNo(no) {
		f.Add("customer_no", "LENGTH")
	}
	note := optNote(f, "note", in.Note, 500)
	ups := uploadIDs(f, in.Uploads)
	if err := f.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	if err := s.lookupAllowed(ctx, m); err != nil {
		return err
	}
	var out *Link
	var fail error
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		c, err := scanCustomer(tx.QueryRow(ctx, `SELECT `+customerCols+customerFrom+`WHERE db.public_id = $1
			AND db.integration_status = 'ACTIVE' AND NOT c.deleted_in_source AND upper(btrim(c.customer_no)) = upper($2)
			ORDER BY c.id LIMIT 1`, dbPub, no))
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.Fields{"customer_no": "NOT_FOUND"}.Err()
		}
		if err != nil {
			return err
		}
		o, err := s.submit(ctx, tx, m, c, submitIn{via: viaManual, uploads: ups, note: note})
		if err != nil {
			return err
		}
		switch {
		case o.result == resNotFound:
			return httpx.Fields{"customer_no": "NOT_FOUND"}.Err()
		case o.conflict:
			// I4a-6: pengajuan kedua untuk customer yang sudah dipegang member lain belum bisa disimpan (SK-6, A-10).
			// Transaksi tetap di-commit agar catatan audit percobaan tersimpan.
			fail = httpx.ErrConflict("customer sedang diproses").With("reason", "CUSTOMER_UNAVAILABLE")
			return nil
		}
		out, err = s.linkByID(ctx, tx, m, o.mappingID)
		return err
	})
	if err != nil {
		return err
	}
	if fail != nil {
		return fail
	}
	httpx.Data(w, 201, out, nil)
	return nil
}

// handleSubmitDocuments: hanya saat menunggu dokumen (RM-4). Pengajuan kembali ke antrean admin.
func (s *Service) handleSubmitDocuments(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Uploads []string `json:"upload_ids"`
		Note    *string  `json:"note"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	f := httpx.Fields{}
	ups := uploadIDs(f, in.Uploads)
	note := optNote(f, "note", in.Note, 500)
	if err := f.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	var out *Link
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		l, err := s.linkParam(ctx, tx, r, true)
		if err != nil {
			return err
		}
		// HD-13: kiriman ulang dengan upload_ids yang sama (jawaban pertama hilang di jaringan) dijawab dengan status
		// saat ini tanpa menulis apa pun. Tiket unggah sekali pakai menjadi kuncinya.
		if replay, err := documentsReplay(ctx, tx, m, l.internalID, ups); err != nil {
			return err
		} else if replay {
			out, err = s.linkByID(ctx, tx, m, l.internalID)
			return err
		}
		if l.Status != "WAITING_MEMBER_DOCUMENT" {
			return httpx.ErrConflict("pengajuan tidak sedang menunggu dokumen").With("reason", l.Status)
		}
		var round int
		if err := tx.QueryRow(ctx, `SELECT coalesce(max(submission_round), 1) + 1 FROM mapping_evidence WHERE mapping_id = $1`,
			l.internalID).Scan(&round); err != nil {
			return err
		}
		if err := s.consumeUploads(ctx, tx, m, l.internalID, round, ups); err != nil {
			return err
		}
		now := s.now()
		if _, err := tx.Exec(ctx, `UPDATE membership_customer_mappings SET status = 'PENDING_VERIFICATION', no_response = false
			WHERE id = $1`, l.internalID); err != nil {
			return err
		}
		uid := m.UserID
		if err := history(ctx, tx, l.internalID, strp(l.Status), "PENDING_VERIFICATION", "MEMBER", &uid, note, now); err != nil {
			return err
		}
		out, err = s.linkByID(ctx, tx, m, l.internalID)
		return err
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// documentsReplay: semua upload_ids milik member ini sudah terpakai sebagai dokumen tambahan pada satu kiriman
// (satu submission_round ≥ 2) untuk mapping ini, dan kiriman itu adalah yang terakhir.
func documentsReplay(ctx context.Context, tx pgx.Tx, m *members.Member, mappingID int64, ids []uuid.UUID) (bool, error) {
	if len(ids) == 0 {
		return false, nil
	}
	var matched, rounds int
	var round, last *int
	err := tx.QueryRow(ctx, `SELECT count(*), count(DISTINCT e.submission_round), max(e.submission_round),
		  (SELECT max(submission_round) FROM mapping_evidence WHERE mapping_id = $3)
		FROM upload_tickets t JOIN mapping_evidence e ON e.id = t.mapping_evidence_id
		WHERE t.public_id = ANY($1) AND t.owner_type = 'MEMBER' AND t.owner_id = $2 AND t.purpose = 'MAPPING_EVIDENCE'
		  AND e.mapping_id = $3 AND e.submission_round >= 2`, ids, m.UserID, mappingID).Scan(&matched, &rounds, &round, &last)
	if err != nil {
		return false, err
	}
	return matched == len(ids) && rounds == 1 && round != nil && last != nil && *round == *last, nil
}

// ---- unggah bukti (AP-3, I4-4) ----

var evidenceTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

const maxEvidenceBytes = 5242880 // kontrak UploadTicket (RG-9)

func (s *Service) handleCreateUpload(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		ContentType string `json:"content_type"`
		Size        int64  `json:"size_bytes"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	f := httpx.Fields{}
	if !evidenceTypes[in.ContentType] {
		f.Add("content_type", "INVALID")
	}
	if in.Size < 1 || in.Size > maxEvidenceBytes {
		f.Add("size_bytes", "OUT_OF_RANGE")
	}
	if err := f.Err(); err != nil {
		return err
	}
	if s.store == nil {
		return errNoStore
	}
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	ttlMin, err := setting[int64](ctx, s.pool, "uploads.ticket_ttl_minutes")
	if err != nil {
		return err
	}
	// Batas jumlah tiket aktif per member: tiga foto per pengajuan, beberapa pengajuan sekaligus.
	var active int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM upload_tickets WHERE owner_type = 'MEMBER' AND owner_id = $1
		AND consumed_at IS NULL AND expires_at > $2`, m.UserID, s.now()).Scan(&active); err != nil {
		return err
	}
	if active >= 20 {
		return httpx.RateLimited("RATE_LIMITED", int(ttlMin)*60)
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	key := "evidence/" + hex.EncodeToString(b)
	ttl := time.Duration(ttlMin) * time.Minute
	pub := uuid.New()
	now := s.now()
	if _, err := s.pool.Exec(ctx, `INSERT INTO upload_tickets (public_id, purpose, owner_type, owner_id, object_key, content_type,
		size_bytes, created_at, expires_at) VALUES ($1, 'MAPPING_EVIDENCE', 'MEMBER', $2, $3, $4, $5, $6, $7)`,
		pub, m.UserID, key, in.ContentType, in.Size, now, now.Add(ttl)); err != nil {
		return err
	}
	u, exp := s.store.SignPut(key, in.ContentType, in.Size, ttl)
	httpx.Data(w, 201, map[string]any{"upload_id": pub, "upload_url": u, "method": "PUT",
		"headers": map[string]string{"Content-Type": in.ContentType}, "expires_at": exp}, nil)
	return nil
}

// consumeUploads: tiket milik member, belum dipakai, belum kedaluwarsa, dan file-nya sudah diunggah → mapping_evidence.
func (s *Service) consumeUploads(ctx context.Context, tx pgx.Tx, m *members.Member, mappingID int64, round int, ids []uuid.UUID) error {
	if s.store == nil {
		return errNoStore
	}
	now := s.now()
	for i, id := range ids {
		field := "upload_ids." + strconv.Itoa(i)
		var tid int64
		var key, ct string
		var size int
		err := tx.QueryRow(ctx, `SELECT id, object_key, content_type, size_bytes FROM upload_tickets WHERE public_id = $1
			AND owner_type = 'MEMBER' AND owner_id = $2 AND purpose = 'MAPPING_EVIDENCE' AND consumed_at IS NULL
			AND expires_at > $3 FOR UPDATE`, id, m.UserID, now).Scan(&tid, &key, &ct, &size)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.Fields{field: "INVALID"}.Err()
		}
		if err != nil {
			return err
		}
		ok, err := s.store.Exists(key)
		if err != nil {
			return err
		}
		if !ok {
			return httpx.Fields{field: "NOT_UPLOADED"}.Err()
		}
		var ev int64
		if err := tx.QueryRow(ctx, `INSERT INTO mapping_evidence (mapping_id, object_key, content_type, size_bytes,
			submission_round, uploaded_by_type, uploaded_by_id, uploaded_at) VALUES ($1, $2, $3, $4, $5, 'MEMBER', $6, $7)
			RETURNING id`, mappingID, key, ct, size, round, m.UserID, now).Scan(&ev); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE upload_tickets SET consumed_at = $2, mapping_evidence_id = $3 WHERE id = $1`,
			tid, now, ev); err != nil {
			return err
		}
	}
	return nil
}
