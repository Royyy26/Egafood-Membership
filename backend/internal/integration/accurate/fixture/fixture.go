// Package fixture adalah adapter Accurate yang membaca data contoh (dokumen 17 §5.2).
//
// Data contoh sudah berbentuk struktur internal (paket accurate), jadi tidak meniru nama field Accurate.
// Skenario gangguan (akun terputus, sesi gagal, lisensi habis, gangguan sementara, batas laju, DO terhapus)
// diatur lewat Dataset. Mode ini ditolak di produksi (config).
package fixture

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"sort"
	"sync"
	"time"

	"egafood-membership/backend/internal/integration/accurate"
)

// Dataset: isi file JSON data contoh.
type Dataset struct {
	Account   Account    `json:"account"`
	Databases []Database `json:"databases"`
}

type Account struct {
	UserID    string   `json:"user_id"`
	UserEmail string   `json:"user_email"`
	Scopes    []string `json:"scopes"`
	// AuthError: semua panggilan dengan token menghasilkan ErrAuth (akun terputus, A-02.5).
	AuthError bool `json:"auth_error"`
}

type Database struct {
	AccurateDBID    int64   `json:"accurate_db_id"`
	Alias           string  `json:"alias"`
	IsAdmin         *bool   `json:"is_admin"`
	DataAccessType  string  `json:"data_access_type"`
	IsSample        bool    `json:"is_sample"`
	LicenseEnd      *string `json:"license_end"`
	AccessibleUntil *string `json:"accessible_until"`
	// Session: OK | SESSION_ERROR | LICENSE_EXPIRED.
	Session string `json:"session"`
	// Hidden: tidak muncul di db-list (DISCOVERY_MISSING).
	Hidden bool `json:"hidden"`
	// TemporaryFailures / RateLimited: jumlah panggilan berikutnya yang gagal dengan kelas itu.
	TemporaryFailures int `json:"temporary_failures"`
	RateLimited       int `json:"rate_limited"`

	Customers      []accurate.CustomerDoc      `json:"customers"`
	Items          []accurate.ItemDoc          `json:"items"`
	DeliveryOrders []accurate.DeliveryOrderDoc `json:"delivery_orders"`
	SalesInvoices  []accurate.SalesInvoiceDoc  `json:"sales_invoices"`
	SalesReturns   []accurate.SalesReturnDoc   `json:"sales_returns"`
	// DeletedDeliveryOrders: ID DO yang sudah dihapus di sumber (rekonsiliasi, EC-D6).
	DeletedDeliveryOrders []int64 `json:"deleted_delivery_orders"`
}

// Adapter aman dipakai bersamaan. Mutate mengubah data contoh (uji dan demo).
type Adapter struct {
	mu       sync.Mutex
	data     Dataset
	pageSize int
	now      func() time.Time
	seq      int
	sessions map[int64]string
	base     string // URL web admin; authorize_url langsung menuju callback (tanpa layar persetujuan Accurate)
}

func New(d Dataset, adminBaseURL string, now func() time.Time) *Adapter {
	if now == nil {
		now = time.Now
	}
	return &Adapter{data: d, pageSize: 50, now: now, sessions: map[int64]string{}, base: adminBaseURL}
}

// Load membaca Dataset dari file JSON.
func Load(path string) (Dataset, error) {
	var d Dataset
	b, err := os.ReadFile(path)
	if err != nil {
		return d, fmt.Errorf("membaca data contoh Accurate: %w", err)
	}
	if err := json.Unmarshal(b, &d); err != nil {
		return d, fmt.Errorf("data contoh Accurate tidak valid: %w", err)
	}
	return d, nil
}

func (a *Adapter) SetPageSize(n int) { a.mu.Lock(); a.pageSize = n; a.mu.Unlock() }

func (a *Adapter) Mutate(fn func(*Dataset)) {
	a.mu.Lock()
	defer a.mu.Unlock()
	fn(&a.data)
}

func (a *Adapter) Source() string { return "FIXTURE" }

// AuthorizeURL: di mode fixture tidak ada layar login Accurate. URL langsung menuju callback dengan kode
// contoh, sehingga alur state dan callback tetap diuji ujung ke ujung.
func (a *Adapter) AuthorizeURL(state, redirectURI string) string {
	q := url.Values{"code": {"fixture-code"}, "state": {state}}
	return redirectURI + "?" + q.Encode()
}

func (a *Adapter) tokens() accurate.Tokens {
	a.seq++
	return accurate.Tokens{
		Access:    fmt.Sprintf("fixture-access-%d", a.seq),
		Refresh:   fmt.Sprintf("fixture-refresh-%d", a.seq),
		ExpiresAt: a.now().Add(15 * 24 * time.Hour), // umur token Accurate 15 hari (Phase 1 A §4.3)
		Scopes:    append([]string(nil), a.data.Account.Scopes...),
		UserID:    a.data.Account.UserID,
		UserEmail: a.data.Account.UserEmail,
	}
}

func (a *Adapter) ExchangeCode(_ context.Context, code, _ string) (accurate.Tokens, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if code == "" || a.data.Account.UserID == "" {
		return accurate.Tokens{}, accurate.ErrAuth
	}
	a.data.Account.AuthError = false
	return a.tokens(), nil
}

func (a *Adapter) RefreshToken(_ context.Context, refresh string) (accurate.Tokens, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if refresh == "" || a.data.Account.AuthError {
		return accurate.Tokens{}, accurate.ErrAuth
	}
	return a.tokens(), nil
}

func (a *Adapter) authed(token string) error {
	if token == "" || a.data.Account.AuthError {
		return accurate.ErrAuth
	}
	return nil
}

func (a *Adapter) ListDatabases(_ context.Context, token string) ([]accurate.Database, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.authed(token); err != nil {
		return nil, err
	}
	var out []accurate.Database
	for _, d := range a.data.Databases {
		if d.Hidden {
			continue
		}
		out = append(out, accurate.Database{AccurateDBID: d.AccurateDBID, Alias: d.Alias, IsAdmin: d.IsAdmin,
			DataAccessType: d.DataAccessType, IsSample: d.IsSample, LicenseEnd: date(d.LicenseEnd),
			AccessibleUntil: date(d.AccessibleUntil)})
	}
	return out, nil
}

func date(s *string) *time.Time {
	if s == nil {
		return nil
	}
	t, err := time.Parse("2006-01-02", *s)
	if err != nil {
		return nil
	}
	return &t
}

func (a *Adapter) db(id int64) *Database {
	for i := range a.data.Databases {
		if a.data.Databases[i].AccurateDBID == id && !a.data.Databases[i].Hidden {
			return &a.data.Databases[i]
		}
	}
	return nil
}

func sessionErr(d *Database) error {
	switch d.Session {
	case "SESSION_ERROR":
		return accurate.ErrSession
	case "LICENSE_EXPIRED":
		return accurate.ErrLicense
	}
	return nil
}

func (a *Adapter) OpenDatabase(_ context.Context, token string, dbID int64) (accurate.Session, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.authed(token); err != nil {
		return accurate.Session{}, err
	}
	d := a.db(dbID)
	if d == nil {
		return accurate.Session{}, accurate.ErrNotFound
	}
	if err := sessionErr(d); err != nil {
		return accurate.Session{}, err
	}
	a.seq++
	s := accurate.Session{Host: "fixture.invalid", ID: fmt.Sprintf("fixture-session-%d-%d", dbID, a.seq)}
	a.sessions[dbID] = s.ID
	return s, nil
}

func (a *Adapter) CheckSession(_ context.Context, c accurate.Conn) (bool, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.authed(c.AccessToken); err != nil {
		return false, err
	}
	d := a.db(c.AccurateDBID)
	if d == nil || sessionErr(d) != nil {
		return false, nil
	}
	return c.Session.ID != "" && a.sessions[c.AccurateDBID] == c.Session.ID, nil
}

// call memeriksa token, sesi, dan gangguan yang dijadwalkan sebelum setiap pengambilan data.
func (a *Adapter) call(c accurate.Conn) (*Database, error) {
	if err := a.authed(c.AccessToken); err != nil {
		return nil, err
	}
	d := a.db(c.AccurateDBID)
	if d == nil {
		return nil, accurate.ErrNotFound
	}
	if err := sessionErr(d); err != nil {
		return nil, err
	}
	if a.sessions[c.AccurateDBID] != c.Session.ID {
		return nil, accurate.ErrSession
	}
	if d.RateLimited > 0 {
		d.RateLimited--
		return nil, accurate.ErrRateLimited
	}
	if d.TemporaryFailures > 0 {
		d.TemporaryFailures--
		return nil, accurate.ErrTemporary
	}
	return d, nil
}

func raw(v any) json.RawMessage {
	b, _ := json.Marshal(map[string]any{"source": "fixture", "document": v})
	return b
}

func paginate[T any](all []T, page, size int) accurate.Page[T] {
	if page < 1 {
		page = 1
	}
	from := (page - 1) * size
	if from >= len(all) {
		return accurate.Page[T]{}
	}
	to := min(from+size, len(all))
	p := accurate.Page[T]{Items: all[from:to]}
	if to < len(all) {
		p.Next = page + 1
	}
	return p
}

func (a *Adapter) ListCustomersChangedSince(_ context.Context, c accurate.Conn, since time.Time, page int) (accurate.Page[accurate.Fetched[accurate.CustomerDoc]], error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.call(c)
	if err != nil {
		return accurate.Page[accurate.Fetched[accurate.CustomerDoc]]{}, err
	}
	var all []accurate.Fetched[accurate.CustomerDoc]
	for _, x := range sortedByUpdate(d.Customers, func(x accurate.CustomerDoc) (time.Time, int64) { return x.LastUpdate, x.ID }) {
		if !x.LastUpdate.Before(since) {
			all = append(all, accurate.Fetched[accurate.CustomerDoc]{Value: x, Raw: raw(x)})
		}
	}
	return paginate(all, page, a.pageSize), nil
}

func (a *Adapter) ListItems(_ context.Context, c accurate.Conn, page int) (accurate.Page[accurate.Fetched[accurate.ItemDoc]], error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.call(c)
	if err != nil {
		return accurate.Page[accurate.Fetched[accurate.ItemDoc]]{}, err
	}
	var all []accurate.Fetched[accurate.ItemDoc]
	for _, x := range sortedByUpdate(d.Items, func(x accurate.ItemDoc) (time.Time, int64) { return x.LastUpdate, x.ID }) {
		all = append(all, accurate.Fetched[accurate.ItemDoc]{Value: x, Raw: raw(x)})
	}
	return paginate(all, page, a.pageSize), nil
}

func sortedByUpdate[T any](in []T, key func(T) (time.Time, int64)) []T {
	out := append([]T(nil), in...)
	sort.SliceStable(out, func(i, j int) bool {
		ti, ii := key(out[i])
		tj, ij := key(out[j])
		if !ti.Equal(tj) {
			return ti.Before(tj)
		}
		return ii < ij
	})
	return out
}

func deleted(d *Database, id int64) bool {
	for _, x := range d.DeletedDeliveryOrders {
		if x == id {
			return true
		}
	}
	return false
}

func (a *Adapter) ListChangedSince(_ context.Context, c accurate.Conn, e accurate.Entity, since time.Time, page int) (accurate.Page[accurate.Ref], error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.call(c)
	if err != nil {
		return accurate.Page[accurate.Ref]{}, err
	}
	var refs []accurate.Ref
	switch e {
	case accurate.DeliveryOrder:
		for _, x := range d.DeliveryOrders {
			if !deleted(d, x.ID) {
				refs = append(refs, accurate.Ref{ID: x.ID, LastUpdate: x.LastUpdate})
			}
		}
	case accurate.SalesInvoice:
		for _, x := range d.SalesInvoices {
			refs = append(refs, accurate.Ref{ID: x.ID, LastUpdate: x.LastUpdate})
		}
	case accurate.SalesReturn:
		for _, x := range d.SalesReturns {
			refs = append(refs, accurate.Ref{ID: x.ID, LastUpdate: x.LastUpdate})
		}
	default:
		return accurate.Page[accurate.Ref]{}, fmt.Errorf("ListChangedSince tidak mendukung %s", e)
	}
	var out []accurate.Ref
	for _, r := range sortedByUpdate(refs, func(r accurate.Ref) (time.Time, int64) { return r.LastUpdate, r.ID }) {
		if !r.LastUpdate.Before(since) {
			out = append(out, r)
		}
	}
	return paginate(out, page, a.pageSize), nil
}

func (a *Adapter) GetDeliveryOrder(_ context.Context, c accurate.Conn, id int64) (accurate.Fetched[accurate.DeliveryOrderDoc], error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.call(c)
	if err != nil {
		return accurate.Fetched[accurate.DeliveryOrderDoc]{}, err
	}
	for _, x := range d.DeliveryOrders {
		if x.ID == id && !deleted(d, id) {
			return accurate.Fetched[accurate.DeliveryOrderDoc]{Value: x, Raw: raw(x)}, nil
		}
	}
	return accurate.Fetched[accurate.DeliveryOrderDoc]{}, accurate.ErrNotFound
}

func (a *Adapter) GetSalesInvoice(_ context.Context, c accurate.Conn, id int64) (accurate.Fetched[accurate.SalesInvoiceDoc], error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.call(c)
	if err != nil {
		return accurate.Fetched[accurate.SalesInvoiceDoc]{}, err
	}
	for _, x := range d.SalesInvoices {
		if x.ID == id {
			return accurate.Fetched[accurate.SalesInvoiceDoc]{Value: x, Raw: raw(x)}, nil
		}
	}
	return accurate.Fetched[accurate.SalesInvoiceDoc]{}, accurate.ErrNotFound
}

func (a *Adapter) GetSalesReturn(_ context.Context, c accurate.Conn, id int64) (accurate.Fetched[accurate.SalesReturnDoc], error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.call(c)
	if err != nil {
		return accurate.Fetched[accurate.SalesReturnDoc]{}, err
	}
	for _, x := range d.SalesReturns {
		if x.ID == id {
			return accurate.Fetched[accurate.SalesReturnDoc]{Value: x, Raw: raw(x)}, nil
		}
	}
	return accurate.Fetched[accurate.SalesReturnDoc]{}, accurate.ErrNotFound
}

func (a *Adapter) ListDeliveryOrderIDs(_ context.Context, c accurate.Conn, from, to time.Time, page int) (accurate.Page[int64], error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.call(c)
	if err != nil {
		return accurate.Page[int64]{}, err
	}
	f, t := from.Format("2006-01-02"), to.Format("2006-01-02")
	var ids []int64
	for _, x := range d.DeliveryOrders {
		if x.TransDate >= f && x.TransDate <= t && !deleted(d, x.ID) {
			ids = append(ids, x.ID)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return paginate(ids, page, a.pageSize), nil
}

var _ accurate.Adapter = (*Adapter)(nil)

// UserID: identitas pengguna Accurate pada data contoh (uji).
func (a *Adapter) UserID() string { a.mu.Lock(); defer a.mu.Unlock(); return a.data.Account.UserID }
