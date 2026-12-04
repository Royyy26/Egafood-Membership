package demoseed

// Rencana data demo (dokumen 49 P-1). Semua nilai di sini adalah data contoh untuk staging/presentasi, bukan
// keputusan bisnis: aturan poin, katalog, dan konfigurasi asli diisi Egafood lewat layar admin.

// programStart: awal program dan backfill sinkron, sama dengan faktur paling awal di staging-demo.json.
const programStart = "2026-09-01"

// eligibleItems: produk program contoh (item lain di data contoh bukan produk program).
var eligibleItems = []string{"TSG-1KG", "TPT-1KG", "TBR-500", "TTP-500", "TRT-1KG"}

// settings: nilai contoh pengaturan wajib (A-31). Kunci yang sudah ada tidak ditimpa.
var settings = map[string]string{
	"mapping.document_due_days":                   `7`,
	"mapping.claim_approval_threshold_points":     `200000`,
	"mapping.shared_phone_max_customers":          `3`,
	"mapping.auto_link_enabled":                   `true`,
	"mapping.lookup_max_per_hour":                 `30`,
	"points.adjustment_approval_threshold_points": `50`,
	"redemption.high_value_threshold_points":      `1000000`,
	"redemption.number_format":                    `"RDM-{URUT:6}"`,
	"redemption.refund_grace_days":                `30`,
	"reward.low_stock_threshold":                  `3`,
	"sync.last_update_overlap_minutes":            `5`,
	"sync.reconcile_window_days":                  `30`,
	"sync.full_reconcile_window_days":             `365`,
	"sync.full_reconcile_interval_days":           `30`,
	"sync.min_interval_minutes":                   `15`,
	"overview.active_member_days":                 `90`,
	"membership.number_format":                    `"DEMO-{ACAK:8}"`,
	"otp.ttl_seconds":                             `300`,
	"otp.max_attempts":                            `3`,
	"otp.resend_cooldown_seconds":                 `60`,
	"otp.lock_seconds":                            `900`,
	"otp.max_sends_per_hour":                      `5`,
	"uploads.ticket_ttl_minutes":                  `30`,
	"reports.export_retention_days":               `7`,
	"reports.export_max_rows":                     `50000`,
	"unclaimed.deadline_warning_days":             `14`,
}

type reason struct {
	context, code, label string
	note                 bool
	sort                 int
}

var reasons = []reason{
	{"MANUAL_ADJUSTMENT", "KOREKSI_DATA", "Koreksi data yang tidak bisa dicatat di Accurate", true, 10},
	{"MANUAL_ADJUSTMENT", "KOMPENSASI", "Kompensasi keluhan member", true, 20},
	{"MANUAL_ADJUSTMENT", "LAINNYA", "Lainnya", true, 90},
	{"MAPPING_REJECTION", "BUKTI_KURANG", "Bukti tidak cukup untuk membuktikan kepemilikan", false, 10},
	{"MAPPING_REJECTION", "DATA_TIDAK_COCOK", "Data tidak sama dengan data pelanggan di Accurate", false, 20},
	{"MAPPING_REJECTION", "FOTO_TIDAK_TERBACA", "Foto tidak terbaca", false, 30},
	{"MAPPING_REJECTION", "LAINNYA", "Lainnya", true, 90},
	{"REDEMPTION_REJECTION", "STOK_GUDANG_KOSONG", "Stok barang di gudang sedang kosong", false, 10},
	{"REDEMPTION_REJECTION", "ALAMAT_TIDAK_TERJANGKAU", "Alamat di luar jangkauan pengiriman", false, 20},
	{"REDEMPTION_REJECTION", "DATA_TIDAK_SESUAI", "Data penerima tidak bisa dihubungi", false, 30},
	{"REDEMPTION_REJECTION", "LAINNYA", "Lainnya", true, 90},
}

// member demo. customers: nomor customer di data contoh (kosong = belum menghubungkan akun). status: status mapping.
type member struct {
	name, company, category string
	customers               []string
	status                  string // LINKED | PENDING_VERIFICATION | WAITING_MEMBER_DOCUMENT | REJECTED | "" (belum klaim)
	joined                  string
	phone                   string // hanya untuk member tanpa customer; selain itu HP diambil dari customer
}

var demoMembers = []member{
	{"Hendra Wijaya", "CV Sumber Rejeki Pangan", "DISTRIBUTOR", []string{"C-71001", "C-72001"}, "LINKED", "2026-08-20", ""},
	{"Lina Kartika", "PT Mitra Boga Utama", "DISTRIBUTOR", []string{"C-71002"}, "LINKED", "2026-08-21", ""},
	{"Agus Setiawan", "UD Sinar Makmur", "DISTRIBUTOR", []string{"C-71003"}, "LINKED", "2026-08-22", ""},
	{"Yusuf Rahman", "PT Sentral Niaga Boga", "DISTRIBUTOR", []string{"C-72002"}, "LINKED", "2026-08-22", ""},
	{"Dewi Lestari", "Toko Berkah Jaya", "AGENT", []string{"C-71004"}, "LINKED", "2026-08-23", ""},
	{"Budi Santoso", "Toko Sejahtera Abadi", "AGENT", []string{"C-71005"}, "LINKED", "2026-08-24", ""},
	{"Rudi Hartono", "UD Maju Bersama", "AGENT", []string{"C-71006"}, "LINKED", "2026-08-25", ""},
	{"Fitri Handayani", "Toko Abadi Jaya", "AGENT", []string{"C-72003"}, "LINKED", "2026-08-25", ""},
	{"Joko Prasetyo", "UD Rezeki Lancar", "AGENT", []string{"C-72004"}, "LINKED", "2026-08-26", ""},
	{"Sari Wulandari", "Toko Roti Kenanga", "CUSTOMER", []string{"C-71007"}, "LINKED", "2026-08-26", ""},
	{"Sari Indah", "Warung Bu Sari", "CUSTOMER", []string{"C-71008"}, "LINKED", "2026-08-27", ""},
	{"Maya Anggraini", "Kedai Kue Melati", "CUSTOMER", []string{"C-71009"}, "LINKED", "2026-08-28", ""},
	{"Nina Puspita", "Toko Kue Anggrek", "CUSTOMER", []string{"C-72005"}, "LINKED", "2026-08-29", ""},
	{"Andi Saputra", "Bakery Senja", "CUSTOMER", []string{"C-72006"}, "LINKED", "2026-08-30", ""},
	{"Rina Marlina", "Toko Bahan Kue Lestari", "AGENT", []string{"C-71010"}, "PENDING_VERIFICATION", "2026-11-27", ""},
	{"Darto Wibowo", "Warung Pak Darto", "CUSTOMER", []string{"C-72007"}, "PENDING_VERIFICATION", "2026-11-29", ""},
	{"Ratna Sari", "Toko Ibu Ratna", "CUSTOMER", []string{"C-71011"}, "WAITING_MEMBER_DOCUMENT", "2026-11-24", ""},
	{"Eko Purnomo", "Katering Dapur Ceria", "CUSTOMER", []string{"C-71012"}, "REJECTED", "2026-11-18", ""},
	{"Tono Sugiarto", "", "CUSTOMER", nil, "", "2026-12-01", "+6281000009001"},
	{"Wati Susanti", "", "CUSTOMER", nil, "", "2026-12-02", "+6281000009002"},
}

var rewardCategories = []string{"Peralatan dapur", "Elektronik", "Voucher"}

type reward struct {
	category, name, desc, terms, image, status string
	points, stock                              int64
	targets                                    []string
}

var demoRewards = []reward{
	{"Peralatan dapur", "Celemek masak", "Celemek kain tebal dengan kantong depan.", "", "reward-celemek", "ACTIVE", 5, 60, nil},
	{"Peralatan dapur", "Set wadah makanan 5 pcs", "Wadah plastik food grade, tutup rapat.", "", "reward-wadah", "ACTIVE", 12, 40, nil},
	{"Peralatan dapur", "Set pisau dapur", "Lima pisau dengan balok kayu.", "", "reward-pisau", "DRAFT", 15, 10, nil},
	{"Elektronik", "Rice cooker 1,8 liter", "Rice cooker dengan fungsi penghangat.", "Garansi resmi 1 tahun dari produsen.", "reward-rice-cooker", "ACTIVE", 45, 24, nil},
	{"Elektronik", "Blender 2 tabung", "Blender 350 watt dengan tabung kering.", "Garansi resmi 1 tahun dari produsen.", "reward-blender", "ACTIVE", 90, 12, nil},
	{"Elektronik", "Kompor 2 tungku", "Kompor gas dua tungku, rangka baja.", "Garansi resmi 1 tahun dari produsen.", "reward-kompor", "ACTIVE", 180, 6, nil},
	{"Elektronik", "Kulkas 1 pintu", "Kulkas 160 liter hemat listrik.", "Khusus Distributor dan Agen. Garansi resmi 1 tahun.", "reward-kulkas", "ACTIVE", 600, 2, []string{"DISTRIBUTOR", "AGENT"}},
	{"Voucher", "Voucher belanja Rp100.000", "Voucher belanja di toko mitra.", "Berlaku 3 bulan sejak diterima.", "reward-voucher", "ACTIVE", 20, 100, nil},
}

type promo struct {
	kind, title, body, image string
}

var demoPromos = []promo{
	{"BANNER", "Promo Akhir Tahun", "Kumpulkan poin dari setiap pembelian produk program dan tukarkan dengan hadiah pilihan.", "banner-akhir-tahun"},
	{"BANNER", "Tukar Poin Lebih Mudah", "Pilih hadiah di tab Reward, ajukan penukaran, dan pantau statusnya dari aplikasi.", "banner-tukar-poin"},
	{"BANNER", "Program Tabungan Poin", "Setiap pembelian produk program dihitung otomatis menjadi poin.", "banner-tabungan"},
	{"INFO", "Cara Menghubungkan Akun Pelanggan", "Buka Profil → Akun pelanggan, cari nama toko Anda, lalu kirim permintaan hubungkan. Admin akan memeriksa dalam 1–2 hari kerja.", "info-hubungkan"},
	{"INFO", "Resep Roti Manis Sederhana", "Campur tepung terigu protein tinggi, gula, ragi, dan susu. Uleni hingga kalis, diamkan 1 jam, bentuk, lalu panggang 20 menit.", "info-resep"},
}

// redemption demo: member (indeks di members), reward (nama), status akhir.
type redemption struct {
	member int
	reward string
	final  string // REQUESTED | APPROVED | PROCESSING | SHIPPED | COMPLETED | REJECTED
}

var demoRedemptions = []redemption{
	{0, "Kompor 2 tungku", "COMPLETED"},
	{0, "Voucher belanja Rp100.000", "SHIPPED"},
	{1, "Blender 2 tabung", "PROCESSING"},
	{2, "Rice cooker 1,8 liter", "APPROVED"},
	{4, "Set wadah makanan 5 pcs", "REQUESTED"},
	{5, "Celemek masak", "REJECTED"},
	{9, "Celemek masak", "REQUESTED"},
}
