// Halaman publik Kebijakan Privasi & Syarat Ketentuan Ega Vaganza untuk Google Play Console. Tanpa login.
import type { Metadata } from "next";
import Link from "next/link";
import { AuthFrame } from "@/components/AuthFrame";
import { privacyClauses, tncClauses } from "@/lib/legal";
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

export default async function PrivasiPage() {
  const s = await loadSupport();
  return (
    <AuthFrame
      wide
      sub="Kebijakan Privasi & Syarat Ketentuan"
      foot="Kebijakan Privasi dan Syarat & Ketentuan aplikasi Ega Vaganza."
    >
      <h1 className="a-h2">Kebijakan Privasi Ega Vaganza</h1>
      <p className="a-sm ha-lede">
        Halaman ini menjelaskan bagaimana aplikasi mobile Ega Vaganza mengumpulkan, menggunakan, melindungi, dan menghapus data pribadi anggota.
      </p>

      {privacyClauses.map((sec, i) => (
        <section className="ha-sec" key={sec.title}>
          <h2 className="a-h3">{i + 1}. {sec.title}</h2>
          <p className="a-body" style={{ marginTop: 4 }}>{sec.body}</p>
        </section>
      ))}

      <h2 className="a-h2 ha-sec" id="syarat">Syarat &amp; Ketentuan Ega Vaganza</h2>
      {tncClauses.map((sec, i) => (
        <section className="ha-sec" key={sec.title}>
          <h2 className="a-h3">{i + 1}. {sec.title}</h2>
          <p className="a-body" style={{ marginTop: 4 }}>{sec.body}</p>
        </section>
      ))}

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
