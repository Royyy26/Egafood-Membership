// Halaman publik Kebijakan Privasi & Syarat Ketentuan Ega Vaganza untuk Google Play Console. Tanpa login.
import type { Metadata } from "next";
import Link from "next/link";
import { AuthFrame } from "@/components/AuthFrame";
import { bffConfig } from "@/lib/server/config";

export const metadata: Metadata = {
  title: "Kebijakan Privasi & Syarat Ketentuan",
  robots: { index: true, follow: true },
};
export const revalidate = 300;

type Support = { cs_phone: string | null; cs_hours: string | null };

async function loadSupport(): Promise<Support | null> {
  try {
    const r = await fetch(`${bffConfig().apiBaseUrl}/api/v1/public/support`, { next: { revalidate: 300 } });
    if (!r.ok) return null;
    return ((await r.json()) as { data: Support }).data;
  } catch {
    return null;
  }
}

function fmtPhone(e164: string) {
  if (!e164.startsWith("+62") || e164.length < 10) return e164;
  const d = e164.slice(3);
  return `+62 ${d.slice(0, 3)}-${d.slice(3, 7)}${d.length > 7 ? "-" + d.slice(7) : ""}`;
}

const privacySections = [
  {
    title: "1. Data Pribadi yang Dikumpulkan",
    body: "Aplikasi Ega Vaganza mengumpulkan data yang Anda berikan secara langsung maupun yang timbul saat penggunaan layanan, meliputi nama lengkap, nomor HP, email (bila diisi), nama usaha/toko, alamat, area distribusi, foto dokumen pendukung verifikasi akun pelanggan, informasi perangkat yang masuk, serta riwayat transaksi, poin, dan penukaran reward.",
  },
  {
    title: "2. Tujuan Penggunaan Data",
    body: "Data digunakan secara terbatas untuk autentikasi dan keamanan akun, pencocokan serta verifikasi akun pelanggan, penghitungan poin dan tabungan poin, pemrosesan dan pemenuhan reward, pengiriman notifikasi status layanan, peningkatan kualitas aplikasi, serta pencegahan penyalahgunaan.",
  },
  {
    title: "3. Penyimpanan & Keamanan Data",
    body: "Kami menerapkan perlindungan teknis dan operasional termasuk enkripsi komunikasi (HTTPS/TLS), perlindungan kredensial kata sandi, pembatasan akses internal berbasis peran, serta fitur pemantauan dan pencabutan sesi perangkat di menu Keamanan & akun.",
  },
  {
    title: "4. Pembagian Data kepada Pihak Terkait",
    body: "Egafood tidak memperjualbelikan data pribadi anggota. Data hanya dapat dibagikan secara terbatas kepada pihak internal terkait atau mitra pemenuhan reward/logistik sejauh diperlukan untuk menjalankan layanan, atau apabila diwajibkan oleh peraturan perundang-undangan yang berlaku di Republik Indonesia. Nama tampilan dan perolehan poin tahunan Anda pada Leaderboard dapat dilihat oleh sesama anggota.",
  },
  {
    title: "5. Masa Simpan & Penghapusan Data",
    body: "Data pribadi disimpan selama akun Anda aktif atau selama diperlukan untuk memenuhi tujuan layanan dan kewajiban hukum. Anda dapat menghapus akun kapan saja melalui menu Profil → Keamanan & akun → Hapus akun; identitas pribadi Anda akan dihapus atau dianonimkan, sementara catatan transaksi pembukuan non-pribadi tetap disimpan untuk keperluan audit.",
  },
  {
    title: "6. Hak Anggota atas Data Pribadi",
    body: "Anda berhak mengakses ringkasan data profil, meminta pembaruan data melalui layanan member, mengelola perangkat yang aktif, dan mengajukan penghapusan akun.",
  },
];

const tncHighlights = [
  "Satu nomor HP hanya dapat digunakan untuk satu akun Ega Vaganza; anggota bertanggung jawab menjaga kerahasiaan kata sandi dan kode OTP.",
  "Poin dihitung otomatis dari transaksi pembelian/faktur sah akun pelanggan yang telah berstatus Terhubung sesuai konfigurasi program yang aktif.",
  "Poin tidak dapat diuangkan atau dipindahtangankan ke akun lain, dan mengikuti masa berlaku serta mekanisme koreksi program.",
  "Penukaran reward memerlukan akun terverifikasi, saldo poin siap ditukar yang mencukupi, tanpa koreksi poin tertunda, dan selama stok tersedia.",
  "Egafood berhak melakukan pemeriksaan, menahan/membatalkan poin atau penukaran, serta menonaktifkan akun bila ditemukan pelanggaran atau kecurangan.",
];

export default async function PrivasiPage() {
  const s = await loadSupport();
  return (
    <AuthFrame
      wide
      sub="Kebijakan Privasi & Syarat Ketentuan"
      foot="Dokumen resmi kebijakan privasi dan ringkasan syarat ketentuan aplikasi mobile Ega Vaganza."
    >
      <h1 className="a-h2">Kebijakan Privasi Ega Vaganza</h1>
      <p className="a-sm ha-lede">
        Halaman ini menjelaskan bagaimana aplikasi mobile Ega Vaganza mengumpulkan, menggunakan, melindungi, dan menghapus data pribadi anggota.
      </p>

      {privacySections.map((sec) => (
        <section className="ha-sec" key={sec.title}>
          <h2 className="a-h3">{sec.title}</h2>
          <p className="a-body" style={{ marginTop: 4 }}>{sec.body}</p>
        </section>
      ))}

      <section className="ha-sec">
        <h2 className="a-h3">Ringkasan Syarat &amp; Ketentuan</h2>
        <ul className="ha-list">
          {tncHighlights.map((item) => <li key={item}>{item}</li>)}
        </ul>
      </section>

      <section className="ha-sec ha-help">
        <h2 className="a-h3">Kontak Privasi &amp; Penghapusan Akun</h2>
        {s?.cs_phone ? (
          <p className="a-body">
            Hubungi layanan member di <a className="auth-link" href={`tel:${s.cs_phone}`}>{fmtPhone(s.cs_phone)}</a>
            {s.cs_hours ? ` (${s.cs_hours})` : ""} untuk pertanyaan terkait privasi atau data akun Anda.
          </p>
        ) : (
          <p className="a-body">
            Untuk pertanyaan terkait privasi data, silakan hubungi layanan member melalui menu Bantuan di dalam aplikasi Ega Vaganza.
          </p>
        )}
        <p className="a-sm" style={{ marginTop: 10 }}>
          Ingin menghapus akun? Lihat panduan lengkap di <Link className="auth-link" href="/hapus-akun">Halaman Hapus Akun</Link>.
        </p>
      </section>
    </AuthFrame>
  );
}
