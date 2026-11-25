// Package points adalah mesin poin (tahap I-3a; dokumen 20 §3–§4, §6). Satu-satunya penulis ledger dari DO
// adalah Evaluate. Sinkron hanya menyimpan dokumen lalu mengantrekan evaluasi.
package points

import (
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"egafood-membership/backend/internal/platform/jobs"
)

type Service struct {
	pool *pgxpool.Pool
	jobs *jobs.Client
	now  func() time.Time
	// MaxAttempts: percobaan points.evaluate_do sebelum DO ditandai Perlu ditinjau (dokumen 20 §6).
	MaxAttempts int
}

func New(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, now: time.Now, MaxAttempts: 5}
}

// SetJobs memasang client River.
func (s *Service) SetJobs(c *jobs.Client) { s.jobs = c }

// SetClock untuk uji.
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// dateOf: tanggal bisnis dari waktu. Zona dari pengaturan belum ada; sama dengan I-2, zona server dipakai.
func dateOf(t time.Time) time.Time {
	t = t.In(time.Local)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func (s *Service) today() time.Time { return dateOf(s.now()) }

// ClaimDeadline: hari terakhir DO UNCLAIMED masih bisa diklaim (Contoh 5, TD-27).
func ClaimDeadline(transDate time.Time, windowDays int) time.Time {
	return transDate.AddDate(0, 0, windowDays)
}

// Claimable: mapping yang di-link pada tanggal linkedOn menjangkau DO bertanggal transDate.
func Claimable(transDate, linkedOn time.Time, windowDays int) bool {
	return !linkedOn.After(ClaimDeadline(transDate, windowDays))
}
