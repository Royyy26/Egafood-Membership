"use client";

// A-16 Validasi poin (dokumen 46). Hanya dipakai bila ada program dengan basis aktivasi Manual (OBD-04): poin DO
// dari program itu tetap pending sampai admin memvalidasi. Data: GET /admin/points/awaiting-validation.
// Tombol Validasi menunggu keputusan alur validasi (dokumen 46 keputusan L-6).
import Link from "next/link";
import { useState } from "react";
import { Icon } from "@/components/Icon";
import { type CompanyRef, fdate } from "../../accurate/common";
import { fmoney } from "../common";
import { Empty, ErrorCard, type MemberRef, type PageMeta, PendingAction, pts, TableFoot, useFetch } from "../../_lengkap/shared";
import { SkeletonRows } from "@/components/ui";

type Row = {
  delivery_order: { id: string; number: string; trans_date: string }; company: CompanyRef; member: MemberRef;
  program: string; eligible_amount: number; target_points: number; pending_since: string;
};
type Res = { data: Row[]; meta: PageMeta & { manual_programs: number } };

export function ValidationScreen({ canPrograms }: { canPrograms: boolean }) {
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  const { data, error, busy } = useFetch<Res>(`/api/bff/points/awaiting-validation?page=${page}&page_size=50`, reload);
  const rows = data?.data ?? [];
  const manual = data?.meta.manual_programs ?? 0;

  return (
    <div className="lk">
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Validasi poin</h1>
          <p className="a-sm">DO dari program dengan basis aktivasi Manual. Poinnya tetap pending sampai admin memvalidasi transaksinya.</p>
        </div>
      </div>
      {error ? <ErrorCard title="Daftar validasi tidak bisa dimuat" text={error} onRetry={() => setReload((n) => n + 1)} />
        : data && manual === 0 ? (
          <div className="a-card">
            <Empty icon="i-check-circle" title="Tidak ada program yang memakai validasi manual"
              text="Semua program aktif mengaktifkan poin otomatis dari faktur. Layar ini terisi bila ada program dengan basis aktivasi Manual." />
            {canPrograms && <div className="a-acts lk-center"><Link className="a-btn sec" href="/poin/aturan">Lihat aturan poin</Link></div>}
          </div>
        ) : (
          <>
            <PendingAction>Tombol Validasi dan validasi massal menunggu keputusan alur validasinya (dokumen 46 keputusan L-6).</PendingAction>
            <div className="a-card lk-card">
              <div className="a-tbl-wrap">
                <table className="a-tbl lk-tbl">
                  <thead><tr><th>DO</th><th>Member</th><th>Program</th><th className="n">Nilai eligible</th><th className="n">Poin</th><th>Menunggu sejak</th><th /></tr></thead>
                  <tbody>
                    {!data && <SkeletonRows cols={7} label="Memuat DO…" />}
                    {rows.map((r) => (
                      <tr key={r.delivery_order.id}>
                        <td><Link href={`/transaksi/do/${r.delivery_order.id}`} className="a-mono">{r.delivery_order.number}</Link>
                          <span className="sub">{fdate(r.delivery_order.trans_date)} · {r.company.name}</span></td>
                        <td><Link href={`/member/${r.member.id}`}>{r.member.name}</Link><span className="sub a-mono">{r.member.membership_number}</span></td>
                        <td>{r.program}</td>
                        <td className="n">{fmoney(String(r.eligible_amount))}</td>
                        <td className="n"><b>{pts.format(r.target_points)}</b></td>
                        <td className="nw">{fdate(r.pending_since)}</td>
                        <td className="n"><button type="button" className="a-btn sec sm" disabled title="Menunggu keputusan alur validasi"><Icon id="i-check" />Validasi</button></td>
                      </tr>
                    ))}
                  </tbody>
                </table>
                {data && rows.length === 0 && <Empty title="Tidak ada DO yang menunggu validasi" />}
              </div>
              <TableFoot meta={data?.meta ?? null} shown={rows.length} busy={busy} onPage={setPage} unit="DO" />
            </div>
          </>
        )}
    </div>
  );
}
