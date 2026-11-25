package integration

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/integration/accurate"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

// ---- database ----

type databaseView struct {
	internalID    int64
	accountStatus string

	ID                    uuid.UUID  `json:"id"`
	Name                  string     `json:"name"`
	AccurateDBID          int64      `json:"accurate_db_id"`
	DisplayStatus         string     `json:"display_status"`
	DiscoveryStatus       string     `json:"discovery_status"`
	IntegrationStatus     string     `json:"integration_status"`
	ConnectionStatus      string     `json:"connection_status"`
	PointProcessingStatus string     `json:"point_processing_status"`
	PauseReason           *string    `json:"point_processing_pause_reason"`
	IsSample              bool       `json:"is_sample"`
	LastSuccessSyncAt     *time.Time `json:"last_success_sync_at"`
	LastFailedSyncAt      *time.Time `json:"last_failed_sync_at"`
	FailingSince          *time.Time `json:"failing_since"`
	PendingPoints         int64      `json:"pending_points"`
	PendingApproval       any        `json:"pending_approval"`
	// Kolom Customer dan DO di hi-fi A-02 (usulan I2, belum ada di kontrak 3.3).
	CustomerCount      int64 `json:"customer_count"`
	DeliveryOrderCount int64 `json:"delivery_order_count"`
}

type cursorView struct {
	Entity    string     `json:"entity"`
	Watermark *time.Time `json:"watermark"`
}

type runView struct {
	ID           uuid.UUID  `json:"id"`
	Entity       string     `json:"entity"`
	TriggerType  string     `json:"trigger_type"`
	Status       string     `json:"status"`
	StartedAt    *time.Time `json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at"`
	FetchedCount int        `json:"fetched_count"`
	FailedCount  int        `json:"failed_count"`
}

type lastError struct {
	Code            string    `json:"code"`
	At              time.Time `json:"at"`
	SuggestedAction string    `json:"suggested_action"`
}

type databaseDetail struct {
	databaseView
	SyncIntervalMinutes   *int             `json:"sync_interval_minutes"`
	BackfillFromDate      *string          `json:"backfill_from_date"`
	LicenseEnd            *string          `json:"license_end"`
	AccessibleUntil       *string          `json:"accessible_until"`
	EligibleProductsCount int              `json:"eligible_products_count"`
	Cursors               []cursorView     `json:"cursors"`
	RecentRuns            []runView        `json:"recent_runs"`
	LastError             *lastError       `json:"last_error"`
	PointsReadiness       *pointsReadiness `json:"points_readiness"`
}

// MarshalJSON meratakan databaseView ke detail (allOf di kontrak).
func (d databaseDetail) MarshalJSON() ([]byte, error) {
	base, err := json.Marshal(d.databaseView)
	if err != nil {
		return nil, err
	}
	extra, err := json.Marshal(struct {
		SyncIntervalMinutes   *int             `json:"sync_interval_minutes"`
		BackfillFromDate      *string          `json:"backfill_from_date"`
		LicenseEnd            *string          `json:"license_end"`
		AccessibleUntil       *string          `json:"accessible_until"`
		EligibleProductsCount int              `json:"eligible_products_count"`
		Cursors               []cursorView     `json:"cursors"`
		RecentRuns            []runView        `json:"recent_runs"`
		LastError             *lastError       `json:"last_error"`
		PointsReadiness       *pointsReadiness `json:"points_readiness"`
	}{d.SyncIntervalMinutes, d.BackfillFromDate, d.LicenseEnd, d.AccessibleUntil, d.EligibleProductsCount,
		d.Cursors, d.RecentRuns, d.LastError, d.PointsReadiness})
	if err != nil {
		return nil, err
	}
	return append(append(base[:len(base)-1], ','), extra[1:]...), nil
}

// displayStatus: satu kolom Status A-02 dari empat status skema (SK-4, dokumen 15). Akun terputus tidak
// mengubah status baris; peringatannya tampil di tingkat halaman (keputusan 9 dokumen 15).
func displayStatus(integration, discovery, connection, processing string) string {
	switch {
	case integration == "DEACTIVATED":
		return "DEACTIVATED"
	case discovery == "DISCOVERY_MISSING": // RDB-6: tetap tampil, berstatus bermasalah
		return "PROBLEM"
	case integration == "INACTIVE":
		return "NOT_ACTIVE"
	case connection == "SESSION_ERROR" || connection == "LICENSE_EXPIRED":
		return "PROBLEM"
	}
	if processing == "RUNNING" {
		return "POINTS_RUNNING"
	}
	return "POINTS_PAUSED"
}

const databaseSelect = `
	SELECT d.id, d.public_id, d.alias, d.accurate_db_id, d.discovery_status, d.integration_status, d.connection_status,
	       d.point_processing_status, d.point_processing_pause_reason, d.is_sample, d.last_success_sync_at,
	       d.last_failed_sync_at, a.connection_status,
	       CASE WHEN d.last_failed_sync_at IS NOT NULL
	                 AND (d.last_success_sync_at IS NULL OR d.last_failed_sync_at > d.last_success_sync_at)
	            THEN COALESCE((SELECT min(r.started_at) FROM sync_runs r WHERE r.accurate_database_id = d.id
	                             AND r.status = 'FAILED'
	                             AND r.started_at > COALESCE(d.last_success_sync_at, '-infinity')),
	                          d.last_failed_sync_at) END,
	       COALESCE((SELECT sum(pa.target_points) FROM point_accruals pa WHERE pa.accurate_database_id = d.id
	                   AND pa.state IN ('PENDING', 'ON_HOLD')), 0)::bigint,
	       (SELECT count(*) FROM accurate_customers c WHERE c.accurate_database_id = d.id AND NOT c.deleted_in_source),
	       (SELECT count(*) FROM delivery_orders o WHERE o.accurate_database_id = d.id AND NOT o.deleted_in_source)
	FROM accurate_databases d JOIN accurate_accounts a ON a.id = d.accurate_account_id`

func scanDatabase(row pgx.Row) (*databaseView, error) {
	v := &databaseView{}
	err := row.Scan(&v.internalID, &v.ID, &v.Name, &v.AccurateDBID, &v.DiscoveryStatus, &v.IntegrationStatus,
		&v.ConnectionStatus, &v.PointProcessingStatus, &v.PauseReason, &v.IsSample, &v.LastSuccessSyncAt,
		&v.LastFailedSyncAt, &v.accountStatus, &v.FailingSince, &v.PendingPoints, &v.CustomerCount, &v.DeliveryOrderCount)
	if err != nil {
		return nil, err
	}
	v.DisplayStatus = displayStatus(v.IntegrationStatus, v.DiscoveryStatus, v.ConnectionStatus, v.PointProcessingStatus)
	return v, nil
}

func (s *Service) listDatabases(ctx context.Context, q db.Q, p *admin.Principal, where string, args ...any) ([]*databaseView, error) {
	sql := databaseSelect + ` WHERE true`
	if where != "" {
		sql += ` AND ` + where
	}
	if !p.AllDatabases {
		args = append(args, scopeIDs(p))
		sql += ` AND d.id = ANY($` + strconv.Itoa(len(args)) + `)`
	}
	rows, err := q.Query(ctx, sql+` ORDER BY d.alias, d.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*databaseView
	for rows.Next() {
		v, err := scanDatabase(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, s.attachApprovals(ctx, q, p, out)
}

func scopeIDs(p *admin.Principal) []int64 {
	if p.DBIDs == nil {
		return []int64{}
	}
	return p.DBIDs
}

func (s *Service) attachApprovals(ctx context.Context, q db.Q, p *admin.Principal, vs []*databaseView) error {
	ids := make([]int64, len(vs))
	for i, v := range vs {
		ids[i] = v.internalID
	}
	m, err := s.adm.PendingApprovals(ctx, q, p, entityDatabase, ids)
	if err != nil {
		return err
	}
	for _, v := range vs {
		if a, ok := m[v.internalID]; ok {
			v.PendingApproval = a
		}
	}
	return nil
}

var displayStatuses = map[string]bool{"POINTS_RUNNING": true, "POINTS_PAUSED": true, "NOT_ACTIVE": true,
	"DEACTIVATED": true, "PROBLEM": true}

func (s *Service) handleListDatabases(w http.ResponseWriter, r *http.Request) error {
	status := r.URL.Query().Get("status")
	if status != "" && !displayStatuses[status] {
		return httpx.Fields{"status": "INVALID"}.Err()
	}
	vs, err := s.listDatabases(r.Context(), s.pool, admin.PrincipalFrom(r.Context()), "")
	if err != nil {
		return err
	}
	out := make([]*databaseView, 0, len(vs))
	for _, v := range vs {
		if status == "" || v.DisplayStatus == status {
			out = append(out, v)
		}
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// databaseParam memuat database dari path. Database di luar data scope dibalas 404 (dokumen 17 §6.1).
func (s *Service) databaseParam(ctx context.Context, q db.Q, r *http.Request) (*databaseView, error) {
	pub, err := uuid.Parse(chi.URLParam(r, "database_id"))
	if err != nil {
		return nil, httpx.ErrNotFound()
	}
	vs, err := s.listDatabases(ctx, q, admin.PrincipalFrom(ctx), `d.public_id = $1`, pub)
	if err != nil {
		return nil, err
	}
	if len(vs) == 0 {
		return nil, httpx.ErrNotFound()
	}
	return vs[0], nil
}

func (s *Service) handleGetDatabase(w http.ResponseWriter, r *http.Request) error {
	v, err := s.databaseParam(r.Context(), s.pool, r)
	if err != nil {
		return err
	}
	d, err := s.detail(r.Context(), v)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, d, nil)
	return nil
}

func (s *Service) detail(ctx context.Context, v *databaseView) (databaseDetail, error) {
	d := databaseDetail{databaseView: *v, Cursors: []cursorView{}, RecentRuns: []runView{}}
	var sessionAt, accErrAt *time.Time
	var accErrCode *string
	err := s.pool.QueryRow(ctx, `
		SELECT d.sync_interval_minutes, to_char(d.backfill_from_date, 'YYYY-MM-DD'), to_char(d.license_end, 'YYYY-MM-DD'),
		       to_char(d.accessible_until, 'YYYY-MM-DD'), d.session_checked_at, a.last_error_at, a.last_error_code,
		       (SELECT count(DISTINCT ep.accurate_item_id) FROM eligible_products ep WHERE ep.accurate_database_id = d.id
		          AND ep.effective_from <= current_date AND (ep.effective_to IS NULL OR ep.effective_to > current_date))
		FROM accurate_databases d JOIN accurate_accounts a ON a.id = d.accurate_account_id WHERE d.id = $1`, v.internalID).
		Scan(&d.SyncIntervalMinutes, &d.BackfillFromDate, &d.LicenseEnd, &d.AccessibleUntil, &sessionAt, &accErrAt,
			&accErrCode, &d.EligibleProductsCount)
	if err != nil {
		return d, err
	}
	wm := map[string]*time.Time{}
	rows, err := s.pool.Query(ctx, `SELECT entity, watermark_last_update FROM sync_cursors WHERE accurate_database_id = $1`, v.internalID)
	if err != nil {
		return d, err
	}
	for rows.Next() {
		var e string
		var t *time.Time
		if err := rows.Scan(&e, &t); err != nil {
			rows.Close()
			return d, err
		}
		wm[e] = t
	}
	rows.Close()
	for _, e := range accurate.Entities {
		d.Cursors = append(d.Cursors, cursorView{Entity: string(e), Watermark: wm[string(e)]})
	}
	rows, err = s.pool.Query(ctx, `SELECT id, entity, trigger_type, status, started_at, finished_at, fetched_count, failed_count
		FROM sync_runs WHERE accurate_database_id = $1 ORDER BY started_at DESC, id DESC LIMIT 10`, v.internalID)
	if err != nil {
		return d, err
	}
	for rows.Next() {
		var id int64
		var rv runView
		if err := rows.Scan(&id, &rv.Entity, &rv.TriggerType, &rv.Status, &rv.StartedAt, &rv.FinishedAt,
			&rv.FetchedCount, &rv.FailedCount); err != nil {
			rows.Close()
			return d, err
		}
		rv.ID = s.runIDs.UUID(id)
		d.RecentRuns = append(d.RecentRuns, rv)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return d, err
	}
	if d.LastError, err = s.lastError(ctx, v, sessionAt, accErrAt, accErrCode); err != nil {
		return d, err
	}
	d.PointsReadiness, err = s.pointsReadiness(ctx, s.pool, v.internalID)
	return d, err
}

// lastError: apa yang gagal dan tindakan yang disarankan (dokumen 15 §3 butir 6). Pesan Accurate hanya di log.
func (s *Service) lastError(ctx context.Context, v *databaseView, sessionAt, accErrAt *time.Time, accErrCode *string) (*lastError, error) {
	at := func(t *time.Time) time.Time {
		if t != nil {
			return *t
		}
		return s.now()
	}
	switch {
	case v.accountStatus == "AUTH_ERROR" || v.accountStatus == "SCOPE_ERROR":
		code := v.accountStatus
		if accErrCode != nil {
			code = *accErrCode
		}
		return &lastError{Code: code, At: at(accErrAt), SuggestedAction: "RECONNECT_ACCOUNT"}, nil
	case v.ConnectionStatus == "SESSION_ERROR":
		return &lastError{Code: "SESSION_ERROR", At: at(sessionAt), SuggestedAction: "RELOAD_SESSION"}, nil
	case v.ConnectionStatus == "LICENSE_EXPIRED":
		return &lastError{Code: "LICENSE_EXPIRED", At: at(sessionAt), SuggestedAction: "RENEW_LICENSE"}, nil
	case v.FailingSince == nil:
		return nil, nil
	}
	var code *string
	var t time.Time
	err := s.pool.QueryRow(ctx, `SELECT error_code, COALESCE(finished_at, started_at) FROM sync_runs
		WHERE accurate_database_id = $1 AND status = 'FAILED' ORDER BY started_at DESC, id DESC LIMIT 1`, v.internalID).Scan(&code, &t)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	le := &lastError{Code: "INTERNAL_ERROR", At: t, SuggestedAction: "CONTACT_SUPPORT"}
	if code != nil {
		le.Code = *code
	}
	switch le.Code {
	case "TEMPORARY_ERROR", "RATE_LIMITED":
		le.SuggestedAction = "RETRY"
	case "SESSION_ERROR":
		le.SuggestedAction = "RELOAD_SESSION"
	case "AUTH_ERROR", "SCOPE_ERROR", "ACCOUNT_DISCONNECTED":
		le.SuggestedAction = "RECONNECT_ACCOUNT"
	case "LICENSE_EXPIRED":
		le.SuggestedAction = "RENEW_LICENSE"
	case "SETTING_REQUIRED":
		le.SuggestedAction = "CONFIGURE_SETTINGS" // usulan I2-4
	}
	return le, nil
}
