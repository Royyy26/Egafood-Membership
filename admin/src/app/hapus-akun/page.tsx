// Halaman publik "Hapus akun" untuk Google Play (dokumen 49 P-4, HA-7; G-34). Tanpa login. Menjelaskan cara menghapus
// akun dari aplikasi, data yang dihapus dan disimpan (TD-15, OBD-38), dan kontak layanan member dari Konfigurasi
// (GET /public/support). Teks akibat mengikuti RN-4 dan masih perlu tinjauan legal sebelum produksi.
import type { Metadata } from "next";
import Link from "next/link";
import { AuthFrame } from "@/components/AuthFrame";
import { bffConfig } from "@/lib/server/config";

export const metadata: Metadata = {
  title: "Hapus akun",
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

/** "+6281234567890" → "+62 812-3456-7890". */
function fmtPhone(e164: string) {
  if (!e164.startsWith("+62") || e164.length < 10) return e164;
  const d = e164.slice(3);
  return `+62 ${d.slice(0, 3)}-${d.slice(3, 7)}${d.length > 7 ? "-" + d.slice(7) : ""}`;
}

const steps = [
  "Buka aplikasi Ega Vaganza dan masuk ke akun Anda.",
  "Pilih Profil, lalu Keamanan & akun, lalu Hapus akun.",
  "Baca akibat penghapusan, centang pernyataan, lalu pilih Lanjutkan.",
  "Ketik nomor HP akun Anda dan masukkan kode verifikasi yang dikirim. Akun langsung dihapus.",
];

const removed = [
  "Nama, nomor HP, email, dan kata sandi",
  "Data usaha: nama toko, nama PIC, alamat, dan area distribusi",
  "Alamat pengiriman di riwayat penukaran",
  "Foto bukti pengajuan akun pelanggan",
  "Perangkat yang terdaftar dan semua sesi masuk",
];

const kept = [
  "Nomor member tanpa nama, sebagai pengganti identitas",
  "Riwayat faktur, poin, dan penukaran tanpa data pribadi, untuk keperluan pembukuan",
  "Catatan audit sistem",
];

export default async function HapusAkunPage() {
  const s = await loadSupport();
  return (
    <AuthFrame wide sub="Hapus akun member" foot="Halaman ini menjelaskan penghapusan akun member aplikasi Ega Vaganza.">
      <h1 className="a-h2">Hapus akun member</h1>
      <p className="a-sm ha-lede">Anda bisa menghapus akun kapan saja langsung dari aplikasi. Penghapusan tidak bisa dibatalkan.</p>

      <section className="ha-sec">
        <h2 className="a-h3">Cara menghapus akun</h2>
        <ol className="ha-list">
          {steps.map((t) => <li key={t}>{t}</li>)}
        </ol>
      </section>

      <section className="ha-sec">
        <h2 className="a-h3">Akibat penghapusan</h2>
        <ul className="ha-list">
          <li>Poin siap ditukar dan poin tertunda hangus dan tidak bisa dikembalikan.</li>
          <li>Akun pelanggan yang terhubung dilepas. Pembelian berikutnya tidak lagi menjadi poin.</li>
          <li>Bila masih ada penukaran yang sedang berjalan, penghapusan ditahan sampai penukaran selesai atau ditolak.</li>
          <li>Nomor HP yang sama bisa dipakai untuk mendaftar lagi sebagai akun baru; poin lama tidak kembali.</li>
        </ul>
      </section>

      <section className="ha-sec ha-two">
        <div>
          <h2 className="a-h3">Data yang dihapus</h2>
          <ul className="ha-list">{removed.map((t) => <li key={t}>{t}</li>)}</ul>
        </div>
        <div>
          <h2 className="a-h3">Data yang tetap disimpan</h2>
          <ul className="ha-list">{kept.map((t) => <li key={t}>{t}</li>)}</ul>
        </div>
      </section>

      <section className="ha-sec ha-help">
        <h2 className="a-h3">Tidak bisa membuka aplikasi?</h2>
        {s?.cs_phone ? (
          <p className="a-body">
            Hubungi layanan member di <a className="auth-link" href={`tel:${s.cs_phone}`}>{fmtPhone(s.cs_phone)}</a>
            {s.cs_hours ? ` (${s.cs_hours})` : ""} dari nomor HP yang terdaftar untuk bantuan menghapus akun.
          </p>
        ) : (
          <p className="a-body">Kontak layanan member belum tersedia. Silakan hapus akun dari aplikasi.</p>
        )}
        <p className="a-sm" style={{ marginTop: 10 }}>
          Baca juga <Link className="auth-link" href="/privasi">Kebijakan Privasi &amp; Syarat Ketentuan Ega Vaganza</Link>.
        </p>
      </section>
    </AuthFrame>
  );
}
