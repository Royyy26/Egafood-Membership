"use client";

// A-07 Detail member (dokumen 46): profil, saldo poin, Customer ID yang diajukan/terhubung, dan 10 mutasi poin
// terakhir. Data: GET /admin/members/{id}. Mapping dan ledger dibatasi data scope admin.
import Link from "next/link";
import { useState } from "react";
import { Icon } from "@/components/Icon";
import { type AdminRef, type CompanyRef, fdate, fdt } from "../../accurate/common";
import { CATEGORY } from "../../transaksi/common";
import { METHOD, STATUS } from "../../mapping/verifikasi/common";
import { AccountChip, ErrorCard, type LedgerRow, LedgerTable, PendingAction, pts, useFetch } from "../../_lengkap/shared";

type Mapping = {
  id: string; status: keyof typeof STATUS; match_method: string; company: CompanyRef; customer_no: string | null;
  submitted_at: string; linked_at: string | null; unlinked_at: string | null;
};
type Detail = {
  id: string; membership_number: string; name: string; phone_masked: string; email: string | null;
  account_status: string; category: string; category_source: string; company_name: string | null;
  pic_name: string | null; address: string | null; distribution_area: string | null; joined_at: string;
  verified_at: string | null; verified_by: AdminRef | null; consent_at: string | null;
  consent_tnc_version: string | null; consent_privacy_version: string | null;
  balance: { pending: number; available: number; debt: number; lifetime_earned: number; lifetime_redeemed: number; lifetime_expired: number; lifetime_reversed: number };
  mappings: Mapping[]; recent_ledger: LedgerRow[]; partially_hidden_by_scope: boolean;
};

const dash = (v: string | null) => v || "—";

export function MemberDetailScreen({ id, canMappings, canLedger, canDOs }: {
  id: string; canMappings: boolean; canLedger: boolean; canDOs: boolean;
}) {
  const [reload, setReload] = useState(0);
  const { data, error } = useFetch<{ data: Detail }>(`/api/bff/members/${id}`, reload);
  const d = data?.data;

  return (
    <div className="lk">
      <Link href="/member" className="a-back lk-back"><Icon id="i-arrow-l" />Daftar member</Link>
      {error ? <ErrorCard title="Member tidak bisa dimuat" text={error} onRetry={() => setReload((n) => n + 1)} />
        : !d ? <div className="a-card o-skel" aria-busy="true"><p className="a-sm">Memuat member…</p></div> : (
          <>
            <div className="a-pagehd">
              <div className="t">
                <h1 className="a-h1 lk-title">{d.name}<AccountChip status={d.account_status} /></h1>
                <p className="a-sm"><span className="a-mono">{d.membership_number}</span> · {CATEGORY[d.category] ?? d.category} · bergabung {fdate(d.joined_at)}</p>
              </div>
            </div>
            {d.partially_hidden_by_scope && (
              <div className="a-note" style={{ marginBottom: 12 }}><Icon id="i-info" /><span className="tx">Sebagian Customer ID dan mutasi poin member ini ada di perusahaan di luar cakupan data Anda, jadi tidak ditampilkan.</span></div>
            )}

            <div className="a-card o-kpi lk-kpi">
              <section><h2>Poin tersedia</h2><span className="o-big">{pts.format(d.balance.available)}</span><span className="o-sub">bisa ditukar</span></section>
              <section><h2>Poin pending</h2><span className="o-big">{pts.format(d.balance.pending)}</span><span className="o-sub">menunggu aktivasi</span></section>
              <section><h2>Utang poin</h2><span className={"o-big" + (d.balance.debt ? "" : " c-zero")}>{pts.format(d.balance.debt)}</span><span className="o-sub">dari retur setelah poin dipakai</span></section>
              <section><h2>Total diperoleh</h2><span className="o-big">{pts.format(d.balance.lifetime_earned)}</span><span className="o-sub">ditukar {pts.format(d.balance.lifetime_redeemed)} · kedaluwarsa {pts.format(d.balance.lifetime_expired)}</span></section>
            </div>

            <div className="lk-grid">
              <section className="a-card lk-sec">
                <h2 className="a-h3">Profil</h2>
                <dl className="a-kv">
                  <dt>HP</dt><dd>{d.phone_masked}</dd>
                  <dt>Email</dt><dd>{dash(d.email)}</dd>
                  <dt>Kategori</dt><dd>{CATEGORY[d.category] ?? d.category}<small className="mu"> · {d.category_source === "ADMIN" ? "ditetapkan admin" : "dipilih member"}</small></dd>
                  <dt>Nama usaha</dt><dd>{dash(d.company_name)}</dd>
                  <dt>PIC</dt><dd>{dash(d.pic_name)}</dd>
                  <dt>Alamat</dt><dd>{dash(d.address)}</dd>
                  <dt>Area distribusi</dt><dd>{dash(d.distribution_area)}</dd>
                  <dt>Terverifikasi</dt><dd>{d.verified_at ? `${fdt(d.verified_at)}${d.verified_by ? ` oleh ${d.verified_by.name}` : ""}` : "Belum"}</dd>
                  <dt>Persetujuan S&amp;K</dt><dd>{d.consent_at ? `${fdt(d.consent_at)} · versi ${dash(d.consent_tnc_version)}` : "—"}</dd>
                </dl>
                <PendingAction>Ubah kategori, tangguhkan, dan nonaktifkan member menunggu keputusan aturannya (dokumen 46 keputusan L-4).</PendingAction>
              </section>

              <section className="a-card lk-sec">
                <h2 className="a-h3">Customer ID Accurate</h2>
                {d.mappings.length === 0 ? <p className="a-sm">Member belum mengajukan Customer ID.</p> : (
                  <table className="a-tbl lk-tbl">
                    <thead><tr><th>Perusahaan</th><th>No. Pelanggan</th><th>Status</th><th>Jalur</th><th /></tr></thead>
                    <tbody>{d.mappings.map((m) => {
                      const [cls, icon, label] = STATUS[m.status] ?? ["neu", "i-info", m.status];
                      return (
                        <tr key={m.id}>
                          <td>{m.company.name}</td>
                          <td className="a-mono">{dash(m.customer_no)}</td>
                          <td><span className={`a-st ${cls}`}><Icon id={icon} />{label}</span>
                            <span className="sub">{m.unlinked_at ? `dicabut ${fdate(m.unlinked_at)}` : m.linked_at ? `sejak ${fdate(m.linked_at)}` : `diajukan ${fdate(m.submitted_at)}`}</span></td>
                          <td>{METHOD[m.match_method] ?? m.match_method}</td>
                          <td className="n">{canMappings && <Link className="a-btn gho sm" href={`/mapping/verifikasi/${m.id}`}>Buka</Link>}</td>
                        </tr>
                      );
                    })}</tbody>
                  </table>
                )}
              </section>
            </div>

            <section className="a-card lk-sec">
              <div className="lk-sechd">
                <h2 className="a-h3">Mutasi poin terakhir</h2>
                {canLedger && <Link className="a-btn gho sm" href={`/poin/ledger?member_id=${d.id}&nama=${encodeURIComponent(d.name)}`}>Lihat semua di Ledger poin<Icon id="i-chev-r" /></Link>}
              </div>
              {d.recent_ledger.length === 0 ? <p className="a-sm">Belum ada mutasi poin.</p>
                : <div className="a-tbl-wrap"><LedgerTable rows={d.recent_ledger} showMember={false} canDOs={canDOs} /></div>}
            </section>
          </>
        )}
    </div>
  );
}
