// Package accurate mendefinisikan adapter Accurate Online (dokumen 17 §5).
//
// Adapter mengembalikan struktur internal milik Egafood Membership, bukan respons Accurate. Hanya operasi yang
// endpoint-nya VERIFIED di Phase 1 A §4.1 yang ada di sini. Implementasi `fixture` membaca data contoh;
// implementasi `http` dan mapper respons nyata ditulis di I-7 setelah POC.
package accurate

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// Entity adalah jenis dokumen yang disinkronkan (sync_cursors.entity).
type Entity string

const (
	Customer      Entity = "CUSTOMER"
	Item          Entity = "ITEM"
	DeliveryOrder Entity = "DELIVERY_ORDER"
	SalesInvoice  Entity = "SALES_INVOICE"
	SalesReturn   Entity = "SALES_RETURN"
)

// Entities dalam urutan sinkron per database (dokumen 20 §5.1).
var Entities = []Entity{Customer, Item, DeliveryOrder, SalesInvoice, SalesReturn}

func (e Entity) Valid() bool {
	for _, x := range Entities {
		if x == e {
			return true
		}
	}
	return false
}

// Tokens hasil ExchangeCode / RefreshToken. UserID dan UserEmail mengidentifikasi akun Accurate.
type Tokens struct {
	Access    string
	Refresh   string
	ExpiresAt time.Time
	Scopes    []string
	UserID    string
	UserEmail string
}

// Database dari ListDatabases (db-list).
type Database struct {
	AccurateDBID    int64
	Alias           string
	IsAdmin         *bool
	DataAccessType  string
	IsSample        bool
	LicenseEnd      *time.Time
	AccessibleUntil *time.Time
}

// Session hasil OpenDatabase. Host dan ID sesi disimpan terenkripsi di accurate_databases.
type Session struct {
	Host string `json:"host"`
	ID   string `json:"id"`
}

// Conn: kredensial untuk panggilan per database.
type Conn struct {
	AccessToken  string
	AccurateDBID int64
	Session      Session
}

// Ref: satu baris hasil daftar (ID + lastUpdate), untuk diambil detailnya.
type Ref struct {
	ID         int64
	LastUpdate time.Time
}

// Page: satu halaman hasil daftar. Next = 0 bila halaman terakhir.
type Page[T any] struct {
	Items []T
	Next  int
}

// Fetched: dokumen beserta payload mentahnya (disimpan di accurate_raw_documents, TD-06).
type Fetched[T any] struct {
	Value T
	Raw   json.RawMessage
}

type CustomerDoc struct {
	ID          int64     `json:"id"`
	CustomerNo  string    `json:"customer_no"`
	Name        string    `json:"name"`
	MobilePhone string    `json:"mobile_phone"`
	WhatsappNo  string    `json:"whatsapp_no"`
	Email       string    `json:"email"`
	Category    string    `json:"category_name"`
	Suspended   bool      `json:"suspended"`
	Address     string    `json:"address"`
	Branch      string    `json:"branch_name"`
	LastUpdate  time.Time `json:"last_update"`
}

type ItemDoc struct {
	ID         int64     `json:"id"`
	ItemNo     string    `json:"item_no"`
	Name       string    `json:"name"`
	Category   string    `json:"category_name"`
	Suspended  bool      `json:"suspended"`
	LastUpdate time.Time `json:"last_update"`
}

// DeliveryOrderDoc: kolom bertanda [P-01] boleh kosong sampai POC memastikan sumbernya (dokumen 18 0004).
type DeliveryOrderDoc struct {
	ID                 int64     `json:"id"`
	Number             string    `json:"number"`
	TransDate          string    `json:"trans_date"` // YYYY-MM-DD
	CustomerID         int64     `json:"customer_id"`
	CustomerNo         string    `json:"customer_no"`
	Status             string    `json:"status"`
	ApprovalStatus     string    `json:"approval_status"`
	Currency           string    `json:"currency_code"`
	InclusiveTax       *bool     `json:"inclusive_tax"`
	Taxable            *bool     `json:"taxable"`
	HeaderCashDiscount *string   `json:"header_cash_discount"`
	Lines              []DOLine  `json:"lines"`
	LastUpdate         time.Time `json:"last_update"`
}

// Angka desimal dikirim sebagai string agar tidak kehilangan presisi (SK-9).
type DOLine struct {
	LineID       *int64  `json:"line_id"`
	ItemID       int64   `json:"item_id"`
	ItemNo       string  `json:"item_no"`
	ItemName     string  `json:"item_name"`
	Quantity     string  `json:"quantity"`
	Unit         string  `json:"unit_name"`
	UnitPrice    *string `json:"unit_price"`
	DiscPercent  *string `json:"disc_percent"`
	CashDiscount *string `json:"cash_discount"`
	TaxAmount    *string `json:"tax_amount"`
	TaxBase      *string `json:"tax_base_amount"`
}

type SalesInvoiceDoc struct {
	ID              int64     `json:"id"`
	Number          string    `json:"number"`
	TransDate       string    `json:"trans_date"`
	CustomerID      int64     `json:"customer_id"`
	StatusName      string    `json:"status_name"`
	TotalAmount     *string   `json:"total_amount"`
	PrimeOwing      *string   `json:"prime_owing"`
	LastPaymentDate *string   `json:"last_payment_date"`
	Lines           []SILine  `json:"lines"`
	LastUpdate      time.Time `json:"last_update"`
}

type SILine struct {
	ItemID   *int64  `json:"item_id"`
	Quantity *string `json:"quantity"`
	Amount   *string `json:"amount"`
	DONumber string  `json:"delivery_order_number"` // [P-11]
}

type SalesReturnDoc struct {
	ID            int64     `json:"id"`
	Number        string    `json:"number"`
	TransDate     string    `json:"trans_date"`
	CustomerID    int64     `json:"customer_id"`
	ReturnType    string    `json:"return_type"`
	InvoiceNumber string    `json:"invoice_number"`
	DONumber      string    `json:"delivery_order_number"`
	Lines         []SRLine  `json:"lines"`
	LastUpdate    time.Time `json:"last_update"`
}

type SRLine struct {
	ItemID   int64  `json:"item_id"`
	Quantity string `json:"quantity"`
}

// Adapter: operasi VERIFIED (dokumen 17 §5.1). Semua error memakai kelas di bawah.
type Adapter interface {
	// Source: nilai accurate_raw_documents.source (ACCURATE atau FIXTURE).
	Source() string
	AuthorizeURL(state, redirectURI string) string
	ExchangeCode(ctx context.Context, code, redirectURI string) (Tokens, error)
	RefreshToken(ctx context.Context, refresh string) (Tokens, error)
	ListDatabases(ctx context.Context, accessToken string) ([]Database, error)
	OpenDatabase(ctx context.Context, accessToken string, dbID int64) (Session, error)
	CheckSession(ctx context.Context, c Conn) (bool, error)

	ListCustomersChangedSince(ctx context.Context, c Conn, since time.Time, page int) (Page[Fetched[CustomerDoc]], error)
	ListItems(ctx context.Context, c Conn, page int) (Page[Fetched[ItemDoc]], error)
	ListChangedSince(ctx context.Context, c Conn, e Entity, since time.Time, page int) (Page[Ref], error)
	GetDeliveryOrder(ctx context.Context, c Conn, id int64) (Fetched[DeliveryOrderDoc], error)
	GetSalesInvoice(ctx context.Context, c Conn, id int64) (Fetched[SalesInvoiceDoc], error)
	GetSalesReturn(ctx context.Context, c Conn, id int64) (Fetched[SalesReturnDoc], error)
	// ListDeliveryOrderIDs: DO dengan trans_date dalam [from, to] (rekonsiliasi, backfill).
	ListDeliveryOrderIDs(ctx context.Context, c Conn, from, to time.Time, page int) (Page[int64], error)
}

// Kelas error (Phase 1 A §4.10, dokumen 20 §5.7).
var (
	ErrAuth        = errors.New("accurate: otorisasi ditolak")
	ErrScope       = errors.New("accurate: scope tidak cukup")
	ErrSession     = errors.New("accurate: sesi database tidak valid")
	ErrRateLimited = errors.New("accurate: batas laju")
	ErrTemporary   = errors.New("accurate: gangguan sementara")
	ErrLicense     = errors.New("accurate: lisensi database habis")
	ErrNotFound    = errors.New("accurate: dokumen tidak ada")
)

// Code mengembalikan kode internal untuk disimpan di kolom last_error_code / error_code.
func Code(err error) string {
	switch {
	case errors.Is(err, ErrAuth):
		return "AUTH_ERROR"
	case errors.Is(err, ErrScope):
		return "SCOPE_ERROR"
	case errors.Is(err, ErrSession):
		return "SESSION_ERROR"
	case errors.Is(err, ErrRateLimited):
		return "RATE_LIMITED"
	case errors.Is(err, ErrTemporary):
		return "TEMPORARY_ERROR"
	case errors.Is(err, ErrLicense):
		return "LICENSE_EXPIRED"
	case errors.Is(err, ErrNotFound):
		return "NOT_FOUND"
	}
	return "INTERNAL_ERROR"
}
