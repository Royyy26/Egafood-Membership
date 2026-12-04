package dashboard

// Ekspor laporan A-25 (I7-3–I7-6, dokumen 44). Permintaan ekspor dicatat di report_exports dan audit log dalam satu
// transaksi, lalu job reports.export membuat file Excel/PDF ke penyimpanan blob. File hanya bisa diunduh pemiliknya
// sampai kedaluwarsa (reports.export_retention_days); job pembersih menghapus file yang lewat masa simpan.

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/platform/jobs"
)

// exportStore: kemampuan blob yang dipakai ekspor.
type exportStore interface {
	Write(key string, data []byte) error
	Open(key string) (io.ReadSeekCloser, error)
	Delete(key string) error
}

type ExportArgs struct {
	ExportID int64 `json:"export_id"`
}

func (ExportArgs) Kind() string { return "reports.export" }

type CleanupArgs struct{}

func (CleanupArgs) Kind() string { return "reports.export_cleanup" }

const cleanupInterval = time.Hour

var formats = map[string]struct{ ext, ct string }{
	"XLSX": {"xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"},
	"PDF":  {"pdf", "application/pdf"},
}

// Workers mendaftarkan job ekspor dan pembersih.
func (s *Service) Workers(w *river.Workers) error {
	if err := river.AddWorkerSafely(w, &exportWorker{s: s}); err != nil {
		return err
	}
	return river.AddWorkerSafely(w, &cleanupWorker{s: s})
}

func Periodic() []*river.PeriodicJob {
	return []*river.PeriodicJob{river.NewPeriodicJob(river.PeriodicInterval(cleanupInterval),
		func() (river.JobArgs, *river.InsertOpts) {
			return CleanupArgs{}, &river.InsertOpts{UniqueOpts: jobs.ActiveUnique}
		}, &river.PeriodicJobOpts{RunOnStart: true})}
}

type exportView struct {
	ID         uuid.UUID         `json:"id"`
	ReportType string            `json:"report_type"`
	Label      string            `json:"label"`
	Format     string            `json:"format"`
	Status     string            `json:"status"`
	Filters    map[string]string `json:"filters"`
	Company    *admin.CompanyRef `json:"company"`
	RowCount   *int              `json:"row_count"`
	FileName   *string           `json:"file_name"`
	FileSize   *int64            `json:"file_size"`
	ErrorCode  *string           `json:"error_code"`
	CreatedAt  time.Time         `json:"created_at"`
	FinishedAt *time.Time        `json:"finished_at"`
	ExpiresAt  *time.Time        `json:"expires_at"`
	id         int64
	fileKey    *string
}

const exportCols = `e.id, e.public_id, e.report_type, e.format, e.status, e.filters, d.public_id, d.alias, e.row_count,
	e.file_name, e.file_size, e.error_code, e.created_at, e.finished_at, e.expires_at, e.file_key`

func scanExport(row pgx.Row) (*exportView, error) {
	v := &exportView{}
	var raw []byte
	var dbPub *uuid.UUID
	var dbName *string
	if err := row.Scan(&v.id, &v.ID, &v.ReportType, &v.Format, &v.Status, &raw, &dbPub, &dbName, &v.RowCount, &v.FileName,
		&v.FileSize, &v.ErrorCode, &v.CreatedAt, &v.FinishedAt, &v.ExpiresAt, &v.fileKey); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &v.Filters); err != nil {
		return nil, err
	}
	if d := reportIndex[v.ReportType]; d != nil {
		v.Label = d.Label
	}
	if dbPub != nil {
		v.Company = &admin.CompanyRef{DatabaseID: *dbPub, Name: *dbName}
	}
	return v, nil
}

type exportBody struct {
	Format  string            `json:"format"`
	Filters map[string]string `json:"filters"`
}

// handleExportCreate: POST /admin/reports/{type}/export. Kunci idempotensi sama → ekspor yang sudah ada.
func (s *Service) handleExportCreate(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	d, err := s.reportDef(ctx, chi.URLParam(r, "type"))
	if err != nil {
		return err
	}
	if d == nil {
		return httpx.ErrNotFound()
	}
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if !admin.ValidIdempotencyKey(key) {
		return httpx.Fields{"Idempotency-Key": "INVALID"}.Err()
	}
	var in exportBody
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if _, ok := formats[in.Format]; !ok {
		return httpx.Fields{"format": "INVALID"}.Err()
	}
	if s.store == nil {
		return httpx.E(503, "EXPORT_UNAVAILABLE", "penyimpanan file ekspor belum disiapkan")
	}
	if ex, err := scanExport(s.pool.QueryRow(ctx, `SELECT `+exportCols+` FROM report_exports e
		LEFT JOIN accurate_databases d ON d.id = e.accurate_database_id
		WHERE e.admin_user_id = $1 AND e.idempotency_key = $2`, p.AdminID, key)); err == nil {
		httpx.Data(w, 202, ex, nil)
		return nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	get := func(k string) string { return in.Filters[k] }
	sc, err := s.scopeFrom(ctx, p, get("database_id"))
	if err != nil {
		return err
	}
	rq, err := s.parseReport(ctx, d, sc, get)
	if err != nil {
		return err
	}
	var maxRows, retention int
	if err := admin.RequireSetting(ctx, s.pool, "reports.export_max_rows", &maxRows); err != nil {
		return err
	}
	if err := admin.RequireSetting(ctx, s.pool, "reports.export_retention_days", &retention); err != nil {
		return err
	}
	n, _, err := s.fetchTotals(ctx, d, rq)
	if err != nil {
		return err
	}
	if n > int64(maxRows) {
		return httpx.E(422, "EXPORT_TOO_LARGE", "terlalu banyak baris untuk satu file").With("max_rows", maxRows).With("rows", n)
	}
	stored := storedFilters(d, rq, sc)
	raw, _ := json.Marshal(stored)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var id int64
	pub := uuid.New()
	if err := tx.QueryRow(ctx, `INSERT INTO report_exports (public_id, admin_user_id, report_type, format, filters,
		  accurate_database_id, scope_database_ids, status, idempotency_key)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'QUEUED', $8) RETURNING id`,
		pub, p.AdminID, d.Type, in.Format, raw, sc.db, sc.ids, key).Scan(&id); err != nil {
		return err
	}
	// I7-6: setiap ekspor tercatat di audit log beserta filternya.
	if err := admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID, Action: "report.export",
		EntityType: "report_export", EntityID: pub.String(), DBID: sc.db,
		After: map[string]any{"report_type": d.Type, "format": in.Format, "filters": stored, "rows": n}}); err != nil {
		return err
	}
	if s.jobs == nil {
		return errors.New("antrean job belum disiapkan")
	}
	if _, err := s.jobs.InsertTx(ctx, tx, ExportArgs{ExportID: id}, &river.InsertOpts{MaxAttempts: 1}); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	ex, err := s.export(ctx, p.AdminID, pub)
	if err != nil {
		return err
	}
	httpx.Data(w, 202, ex, nil)
	return nil
}

// storedFilters: filter yang dipakai, termasuk periode yang sudah dihitung, agar file sama dengan yang diminta.
func storedFilters(d *reportDef, rq *reportQuery, sc *scope) map[string]string {
	out := map[string]string{}
	for k, v := range rq.filters {
		out[k] = v
	}
	if d.Period {
		out["from"], out["to"] = rq.fromDate(), rq.toDate()
	}
	if sc.company != nil {
		out["database_id"] = sc.company.DatabaseID.String()
	}
	return out
}

// scopeFrom: sama dengan scopeOf, dari nilai database_id di badan permintaan.
func (s *Service) scopeFrom(ctx context.Context, p *admin.Principal, v string) (*scope, error) {
	r, _ := http.NewRequestWithContext(ctx, http.MethodGet, "/", nil)
	if v != "" {
		q := r.URL.Query()
		q.Set("database_id", v)
		r.URL.RawQuery = q.Encode()
	}
	return s.scopeOf(ctx, r)
}

func (s *Service) export(ctx context.Context, adminID int64, pub uuid.UUID) (*exportView, error) {
	v, err := scanExport(s.pool.QueryRow(ctx, `SELECT `+exportCols+` FROM report_exports e
		LEFT JOIN accurate_databases d ON d.id = e.accurate_database_id
		WHERE e.admin_user_id = $1 AND e.public_id = $2`, adminID, pub))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, httpx.ErrNotFound()
	}
	return v, err
}

func (s *Service) exportParam(r *http.Request) (*exportView, error) {
	pub, err := uuid.Parse(chi.URLParam(r, "export_id"))
	if err != nil {
		return nil, httpx.ErrNotFound()
	}
	return s.export(r.Context(), admin.PrincipalFrom(r.Context()).AdminID, pub)
}

// handleExportList: "Ekspor saya", 50 terbaru milik admin yang masuk.
func (s *Service) handleExportList(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	rows, err := s.pool.Query(ctx, `SELECT `+exportCols+` FROM report_exports e
		LEFT JOIN accurate_databases d ON d.id = e.accurate_database_id
		WHERE e.admin_user_id = $1 ORDER BY e.created_at DESC, e.id DESC LIMIT 50`, admin.PrincipalFrom(ctx).AdminID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []*exportView{}
	for rows.Next() {
		v, err := scanExport(rows)
		if err != nil {
			return err
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

func (s *Service) handleExportGet(w http.ResponseWriter, r *http.Request) error {
	v, err := s.exportParam(r)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, v, nil)
	return nil
}

// handleExportFile: unduh file milik admin sendiri. Unduhan dicatat di audit log.
func (s *Service) handleExportFile(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	v, err := s.exportParam(r)
	if err != nil {
		return err
	}
	if v.Status != "DONE" || v.fileKey == nil || s.store == nil || (v.ExpiresAt != nil && !v.ExpiresAt.After(s.now())) {
		return httpx.E(409, "EXPORT_NOT_READY", "file ekspor tidak tersedia").With("status", v.Status)
	}
	f, err := s.store.Open(*v.fileKey)
	if err != nil {
		return httpx.ErrNotFound()
	}
	defer f.Close()
	p := admin.PrincipalFrom(ctx)
	var dbID *int64
	_ = s.pool.QueryRow(ctx, `SELECT accurate_database_id FROM report_exports WHERE id = $1`, v.id).Scan(&dbID)
	if err := admin.Audit(ctx, s.pool, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID, Action: "report.export_download",
		EntityType: "report_export", EntityID: v.ID.String(), DBID: dbID}); err != nil {
		return err
	}
	w.Header().Set("Content-Type", formats[v.Format].ct)
	w.Header().Set("Content-Disposition", `attachment; filename="`+*v.FileName+`"`)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(200)
	_, _ = io.Copy(w, f)
	return nil
}

type exportWorker struct {
	river.WorkerDefaults[ExportArgs]
	s *Service
}

func (w *exportWorker) Work(ctx context.Context, j *river.Job[ExportArgs]) error {
	return w.s.runExport(ctx, j.Args.ExportID)
}

// runExport membuat file. Kegagalan dicatat di baris ekspor (FAILED) dan job tidak diulang.
func (s *Service) runExport(ctx context.Context, id int64) error {
	var typ, format string
	var raw []byte
	var dbID *int64
	var ids []int64
	var created time.Time
	err := s.pool.QueryRow(ctx, `UPDATE report_exports SET status = 'RUNNING', started_at = $2
		WHERE id = $1 AND status = 'QUEUED'
		RETURNING report_type, format, filters, accurate_database_id, scope_database_ids, created_at`, id, s.now()).
		Scan(&typ, &format, &raw, &dbID, &ids, &created)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	code, err := s.buildExport(ctx, id, typ, format, raw, dbID, ids, created)
	if err == nil {
		return nil
	}
	slog.Error("ekspor laporan gagal", "export_id", id, "error", err)
	if code == "" {
		code = "INTERNAL"
	}
	_, uerr := s.pool.Exec(ctx, `UPDATE report_exports SET status = 'FAILED', error_code = $2, finished_at = $3
		WHERE id = $1 AND status = 'RUNNING'`, id, code, s.now())
	return uerr
}

func (s *Service) buildExport(ctx context.Context, id int64, typ, format string, raw []byte, dbID *int64, ids []int64,
	created time.Time) (string, error) {
	d, err := s.reportDef(ctx, typ)
	if err != nil {
		return "", err
	}
	f, okFmt := formats[format]
	if d == nil || !okFmt || s.store == nil {
		return "INVALID", errors.New("jenis, format, atau penyimpanan ekspor tidak dikenal")
	}
	var filters map[string]string
	if err := json.Unmarshal(raw, &filters); err != nil {
		return "INVALID", err
	}
	sc := &scope{ids: ids, db: dbID}
	if dbID != nil {
		var pub uuid.UUID
		var name string
		if err := s.pool.QueryRow(ctx, `SELECT public_id, alias FROM accurate_databases WHERE id = $1`, *dbID).Scan(&pub, &name); err != nil {
			return "", err
		}
		sc.company = &admin.CompanyRef{DatabaseID: pub, Name: name}
	}
	rq, err := s.parseReport(ctx, d, sc, func(k string) string { return filters[k] })
	if err != nil {
		return "INVALID", err
	}
	var maxRows, retention int
	if err := admin.RequireSetting(ctx, s.pool, "reports.export_max_rows", &maxRows); err != nil {
		return "SETTING_REQUIRED", err
	}
	if err := admin.RequireSetting(ctx, s.pool, "reports.export_retention_days", &retention); err != nil {
		return "SETTING_REQUIRED", err
	}
	rows, err := s.fetchRows(ctx, d, rq, maxRows+1, 0)
	if err != nil {
		return "", err
	}
	if len(rows) > maxRows {
		return "TOO_LARGE", fmt.Errorf("baris %d melebihi batas %d", len(rows), maxRows)
	}
	_, totals, err := s.fetchTotals(ctx, d, rq)
	if err != nil {
		return "", err
	}
	res := s.newResult(d, rq)
	res.Rows, res.Totals, res.RowCount, res.GeneratedAt = rows, totals, int64(len(rows)), s.now()
	withOpts, err := s.withOptions(ctx, d)
	if err != nil {
		return "", err
	}
	doc := exportDoc{def: d, res: res, filterText: filterText(withOpts, rq)}
	var data []byte
	if format == "XLSX" {
		data, err = doc.xlsx()
	} else {
		data, err = doc.pdf()
	}
	if err != nil {
		return "", err
	}
	u := uuid.New()
	key := "report-exports/" + hex.EncodeToString(u[:])
	if err := s.store.Write(key, data); err != nil {
		return "", err
	}
	name := "laporan-" + strings.ReplaceAll(strings.ToLower(d.Type), "_", "-") + "-" + created.In(time.Local).Format("20060102-150405") + "." + f.ext
	now := s.now()
	tag, err := s.pool.Exec(ctx, `UPDATE report_exports SET status = 'DONE', row_count = $2, file_key = $3, file_name = $4,
		  file_size = $5, finished_at = $6, expires_at = $7 WHERE id = $1 AND status = 'RUNNING'`,
		id, len(rows), key, name, len(data), now, now.AddDate(0, 0, retention))
	if err == nil && tag.RowsAffected() == 0 {
		_ = s.store.Delete(key)
	}
	return "", err
}

// filterText: keterangan cakupan, periode, dan filter untuk kepala file.
func filterText(d *reportDef, rq *reportQuery) []string {
	out := []string{}
	if rq.sc.company != nil {
		out = append(out, "Perusahaan: "+rq.sc.company.Name)
	} else {
		out = append(out, "Cakupan: konsolidasi")
	}
	if d.CrossCompany {
		out = append(out, "Lintas perusahaan (reward tidak terikat perusahaan)")
	}
	if d.Period {
		out = append(out, "Periode: "+idDate(rq.fromDate())+" – "+idDate(rq.toDate()))
	} else {
		out = append(out, "Posisi: "+rq.now.In(time.Local).Format("02-01-2006 15:04"))
	}
	for _, f := range d.Filters {
		v := rq.filters[f.Key]
		if v == "" {
			continue
		}
		label := v
		for _, o := range f.Options {
			if o.Value == v {
				label = o.Label
			}
		}
		out = append(out, f.Label+": "+label)
	}
	return out
}

type cleanupWorker struct {
	river.WorkerDefaults[CleanupArgs]
	s *Service
}

// Work: file yang lewat masa simpan dihapus dari penyimpanan, baris ekspor menjadi EXPIRED.
func (w *cleanupWorker) Work(ctx context.Context, _ *river.Job[CleanupArgs]) error {
	return w.s.cleanupExports(ctx)
}

func (s *Service) cleanupExports(ctx context.Context) error {
	if s.store == nil {
		return nil
	}
	rows, err := s.pool.Query(ctx, `SELECT id, file_key FROM report_exports WHERE status = 'DONE' AND expires_at <= $1 LIMIT 500`, s.now())
	if err != nil {
		return err
	}
	type item struct {
		id  int64
		key string
	}
	var items []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.id, &it.key); err != nil {
			rows.Close()
			return err
		}
		items = append(items, it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, it := range items {
		if err := s.store.Delete(it.key); err != nil {
			return err
		}
		if _, err := s.pool.Exec(ctx, `UPDATE report_exports SET status = 'EXPIRED', file_key = NULL
			WHERE id = $1 AND status = 'DONE'`, it.id); err != nil {
			return err
		}
	}
	return nil
}
