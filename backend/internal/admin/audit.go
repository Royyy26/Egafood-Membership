package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

// AuditEntry satu baris audit log (Phase 1 A §6.2). Ditulis di transaksi yang sama dengan perubahannya.
type AuditEntry struct {
	ActorType  string // ADMIN | MEMBER | SYSTEM
	ActorID    *int64
	Action     string // mis. admin_user.create, approval.execute (RD-6)
	EntityType string
	EntityID   string
	DBID       *int64 // database Accurate terkait, untuk data scope
	Before     any
	After      any
}

func adminActor(p *Principal) (string, *int64) {
	if p == nil {
		return "SYSTEM", nil
	}
	id := p.AdminID
	return "ADMIN", &id
}

// Audit menulis audit log. IP, user agent, dan request_id diambil dari context permintaan.
func Audit(ctx context.Context, q db.Q, e AuditEntry) error {
	c := httpx.ClientFrom(ctx)
	before, err := jsonOrNil(e.Before)
	if err != nil {
		return err
	}
	after, err := jsonOrNil(e.After)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx, `
		INSERT INTO audit_logs (actor_type, actor_id, action, entity_type, entity_id, accurate_database_id,
		                        before_data, after_data, ip, user_agent, request_id)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, $7, $8, NULLIF($9, '')::inet, NULLIF($10, ''), NULLIF($11, ''))`,
		e.ActorType, e.ActorID, e.Action, e.EntityType, e.EntityID, e.DBID, before, after,
		c.IP, c.UserAgent, c.RequestID)
	return err
}

func jsonOrNil(v any) ([]byte, error) {
	if v == nil {
		return nil, nil
	}
	return json.Marshal(v)
}

type auditLogEntry struct {
	ID         string          `json:"id"`
	OccurredAt time.Time       `json:"occurred_at"`
	ActorType  string          `json:"actor_type"`
	Actor      *AdminRef       `json:"actor"`
	Action     string          `json:"action"`
	EntityType string          `json:"entity_type"`
	EntityID   *string         `json:"entity_id"`
	Company    *CompanyRef     `json:"company"`
	Before     json.RawMessage `json:"before"`
	After      json.RawMessage `json:"after"`
	RequestID  *string         `json:"request_id"`
}

// handleListAudit: A-31, terbaru dulu, kursor. Data scope: baris tanpa database terlihat oleh semua pemegang
// izin; baris dengan database hanya bila database itu dalam cakupan (dokumen 19 §5.3).
func (s *Service) handleListAudit(w http.ResponseWriter, r *http.Request) error {
	p := PrincipalFrom(r.Context())
	limit, err := httpx.IntQuery(r, "limit", 20, 1, 100)
	if err != nil {
		return err
	}
	q := r.URL.Query()
	var before *int64
	if c := q.Get("cursor"); c != "" {
		id, err := s.auditIDs.Decode(c)
		if err != nil {
			return httpx.Fields{"cursor": "INVALID"}.Err()
		}
		before = &id
	}
	var actor *uuid.UUID
	if a := q.Get("actor_id"); a != "" {
		id, err := uuid.Parse(a)
		if err != nil {
			return httpx.Fields{"actor_id": "INVALID"}.Err()
		}
		actor = &id
	}
	rows, err := s.pool.Query(r.Context(), `
		SELECT l.id, l.occurred_at, l.actor_type, au.public_id, au.name, l.action, l.entity_type, l.entity_id,
		       d.public_id, d.alias, l.before_data, l.after_data, l.request_id
		FROM audit_logs l
		LEFT JOIN admin_users au ON l.actor_type = 'ADMIN' AND au.id = l.actor_id
		LEFT JOIN accurate_databases d ON d.id = l.accurate_database_id
		WHERE ($1::bigint IS NULL OR l.id < $1)
		  AND ($2::text IS NULL OR l.entity_type = $2)
		  AND ($3::text IS NULL OR l.entity_id = $3)
		  AND ($4::uuid IS NULL OR (l.actor_type = 'ADMIN' AND au.public_id = $4))
		  AND ($5::text IS NULL OR l.action = $5)
		  AND ($6::bigint[] IS NULL OR l.accurate_database_id IS NULL OR l.accurate_database_id = ANY($6))
		ORDER BY l.id DESC
		LIMIT $7`,
		before, nilIfEmpty(q.Get("entity_type")), nilIfEmpty(q.Get("entity_id")), actor,
		nilIfEmpty(q.Get("action")), p.scopeFilter(), limit+1)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []auditLogEntry{}
	var lastID int64
	hasMore := false
	for rows.Next() {
		var (
			e                   auditLogEntry
			id                  int64
			actorID, dbID       *uuid.UUID
			actorName, dbName   *string
			beforeRaw, afterRaw []byte
		)
		if err := rows.Scan(&id, &e.OccurredAt, &e.ActorType, &actorID, &actorName, &e.Action, &e.EntityType,
			&e.EntityID, &dbID, &dbName, &beforeRaw, &afterRaw, &e.RequestID); err != nil {
			return err
		}
		if len(out) == limit {
			hasMore = true
			break
		}
		e.ID = s.auditIDs.Encode(id)
		if actorID != nil {
			e.Actor = &AdminRef{ID: *actorID, Name: *actorName}
		}
		if dbID != nil {
			e.Company = &CompanyRef{DatabaseID: *dbID, Name: *dbName}
		}
		e.Before, e.After = rawOrNull(beforeRaw), rawOrNull(afterRaw)
		out = append(out, e)
		lastID = id
	}
	if err := rows.Err(); err != nil {
		return err
	}
	var next *string
	if hasMore {
		c := s.auditIDs.Encode(lastID)
		next = &c
	}
	httpx.Data(w, 200, out, map[string]any{"next_cursor": next})
	return nil
}

func rawOrNull(b []byte) json.RawMessage {
	if len(b) == 0 {
		return json.RawMessage("null")
	}
	return b
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// handleAuditFacets: pilihan filter A-31 (aksi, jenis data, pelaku admin) yang pernah tercatat dalam data scope.
func (s *Service) handleAuditFacets(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	scope := PrincipalFrom(ctx).scopeFilter()
	const visible = `($1::bigint[] IS NULL OR l.accurate_database_id IS NULL OR l.accurate_database_id = ANY($1))`
	distinct := func(col string) ([]string, error) {
		rows, err := s.pool.Query(ctx, `SELECT DISTINCT l.`+col+` FROM audit_logs l WHERE `+visible+` ORDER BY 1 LIMIT 500`, scope)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, pgx.RowTo[string])
	}
	actions, err := distinct("action")
	if err != nil {
		return err
	}
	types, err := distinct("entity_type")
	if err != nil {
		return err
	}
	rows, err := s.pool.Query(ctx, `SELECT au.public_id, au.name FROM admin_users au
		WHERE EXISTS (SELECT 1 FROM audit_logs l WHERE l.actor_type = 'ADMIN' AND l.actor_id = au.id AND `+visible+`)
		ORDER BY lower(au.name), au.id`, scope)
	if err != nil {
		return err
	}
	actors, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (AdminRef, error) {
		var a AdminRef
		return a, row.Scan(&a.ID, &a.Name)
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, map[string]any{"actions": actions, "entity_types": types, "actors": actors}, nil)
	return nil
}
