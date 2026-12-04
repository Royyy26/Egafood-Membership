"use client";

// A-07 Detail member (dokumen 46): profil, saldo poin, Customer ID yang diajukan/terhubung, dan 10 mutasi poin
// terakhir. Data: GET /admin/members/{id}. Mapping dan ledger dibatasi data scope admin. Dokumen 49 P-2: ubah kategori
// (alasan wajib, audit log) dan catatan internal admin (tidak terlihat member, tidak bisa diubah/dihapus, maks. 500).
import Link from "next/link";
import { useState } from "react";
import { Icon } from "@/components/Icon";
import { type AdminRef, type CompanyRef, fdate, fdt, Hint, useAuthFail, useSubmit, useToast } from "../../accurate/common";
import { CategoryDialog, SOURCE } from "../category";
import { useCategoryNames } from "@/lib/client/categories";
import { METHOD, STATUS } from "../../mapping/verifikasi/common";
import { AccountChip, ErrorCard, type LedgerRow, LedgerTable, PendingAction, pts, useFetch } from "../../_lengkap/shared";
import { SkeletonPage } from "@/components/ui";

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
  mappings: Mapping[]; recent_ledger: LedgerRow[]; partially_hidden_by_scope: boolean; notes: Note[];
};
type Note = { id: string; body: string; created_at: string; created_by: AdminRef };
const NOTE_MAX = 500;

const dash = (v: string | null) => v || "—";

export function MemberDetailScreen({ id, canMappings, canLedger, canDOs, canEdit }: {
  id: string; canMappings: boolean; canLedger: boolean; canDOs: boolean; canEdit: boolean;
}) {
  const CATEGORY = useCategoryNames();
  const [reload, setReload] = useState(0);
  const { data, error } = useFetch<{ data: Detail }>(`/api/bff/members/${id}`, reload);
  const d = data?.data;
  const fail = useAuthFail();
  const [toast, setToast] = useToast();
  const [editCat, setEditCat] = useState(false);

  return (
    <div className="lk">
      <Link href="/member" className="a-back lk-back"><Icon id="i-arrow-l" />Daftar member</Link>
      {error ? <ErrorCard title="Member tidak bisa dimuat" text={error} onRetry={() => setReload((n) => n + 1)} />
        : !d ? <SkeletonPage title={false} label="Memuat member…" /> : (
          <>
            <div className="a-pagehd">
              <div className="t">
                <h1 className="a-h1 lk-title">{d.name}<AccountChip status={d.account_status} /></h1>
                <p className="a-sm"><span className="a-mono">{d.membership_number}</span> · {CATEGORY[d.category] ?? d.category} · bergabung {fdate(d.joined_at)}</p>
              </div>
            </div>
            {d.partially_hidden_by_scope && (
              <div className="a-note mb12"><Icon id="i-info" /><span className="tx">Sebagian Customer ID dan mutasi poin member ini ada di perusahaan di luar cakupan data Anda, jadi tidak ditampilkan.</span></div>
            )}

            <div className="a-card o-kpi lk-kpi">
              <section><h2>Poin tersedia</h2><span className="o-big">{pts.format(d.balance.available)}</span><span className="o-sub">bisa ditukar</span></section>
              <section><h2>Poin tertunda</h2><span className="o-big">{pts.format(d.balance.pending)}</span><span className="o-sub">menunggu aktivasi</span></section>
              <section><h2>Utang poin</h2><span className={"o-big" + (d.balance.debt ? "" : " c-zero")}>{pts.format(d.balance.debt)}</span><span className="o-sub">dari retur setelah poin dipakai</span></section>
              <section><h2>Total diperoleh</h2><span className="o-big">{pts.format(d.balance.lifetime_earned)}</span><span className="o-sub">ditukar {pts.format(d.balance.lifetime_redeemed)} · kedaluwarsa {pts.format(d.balance.lifetime_expired)}</span></section>
            </div>

            <div className="lk-grid">
              <section className="a-card lk-sec">
                <h2 className="a-h3">Profil</h2>
                <dl className="a-kv">
                  <dt>HP</dt><dd>{d.phone_masked}</dd>
                  <dt>Email</dt><dd>{dash(d.email)}</dd>
                  <dt>Kategori</dt>
                  <dd className="lk-catdd">
                    <span>{CATEGORY[d.category] ?? d.category}<small className="mu"> · {d.category_source === "ADMIN" ? "ditetapkan admin" : (SOURCE[d.category_source] ?? d.category_source).toLowerCase()}</small></span>
                    {canEdit && <button type="button" className="a-btn gho sm" onClick={() => setEditCat(true)}>Ubah</button>}
                  </dd>
                  <dt>Nama usaha</dt><dd>{dash(d.company_name)}</dd>
                  <dt>PIC</dt><dd>{dash(d.pic_name)}</dd>
                  <dt>Alamat</dt><dd>{dash(d.address)}</dd>
                  <dt>Area distribusi</dt><dd>{dash(d.distribution_area)}</dd>
                  <dt>Terverifikasi</dt><dd>{d.verified_at ? `${fdt(d.verified_at)}${d.verified_by ? ` oleh ${d.verified_by.name}` : ""}` : "Belum"}</dd>
                  <dt>Persetujuan S&amp;K</dt><dd>{d.consent_at ? `${fdt(d.consent_at)} · versi ${dash(d.consent_tnc_version)}` : "—"}</dd>
                </dl>
                <PendingAction>Tangguhkan dan nonaktifkan member menunggu keputusan aturannya.</PendingAction>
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

            <Notes notes={d.notes} memberId={d.id} canEdit={canEdit} onAuth={fail}
              onAdded={() => { setToast({ text: "Catatan tersimpan." }); setReload((n) => n + 1); }} />

            <section className="a-card lk-sec">
              <div className="lk-sechd">
                <h2 className="a-h3">Mutasi poin terakhir</h2>
                {canLedger && <Link className="a-btn gho sm" href={`/poin/ledger?member_id=${d.id}&nama=${encodeURIComponent(d.name)}`}>Lihat semua di Ledger poin<Icon id="i-chev-r" /></Link>}
              </div>
              {d.recent_ledger.length === 0 ? <p className="a-sm">Belum ada mutasi poin.</p>
                : <div className="a-tbl-wrap"><LedgerTable rows={d.recent_ledger} showMember={false} canDOs={canDOs} /></div>}
            </section>
            {editCat && (
              <CategoryDialog row={d} onAuth={fail} onClose={() => setEditCat(false)}
                onDone={(c) => {
                  setToast({ text: `Kategori ${d.name} sekarang ${CATEGORY[c] ?? c}.` });
                  setEditCat(false);
                  setReload((n) => n + 1);
                }} />
            )}
          </>
        )}
      {toast}
    </div>
  );
}

// Catatan internal admin (DP-3): terbaru di atas, tanpa ubah/hapus. Koreksi ditulis sebagai catatan baru.
function Notes({ notes, memberId, canEdit, onAuth, onAdded }: {
  notes: Note[]; memberId: string; canEdit: boolean; onAuth: (e: unknown) => boolean; onAdded: () => void;
}) {
  const [body, setBody] = useState("");
  const [touched, setTouched] = useState(false);
  const [round, setRound] = useState(0);
  return (
    <section className="a-card lk-sec">
      <div className="lk-sechd">
        <h2 className="a-h3">Catatan admin</h2>
        <span className="a-sm">Hanya terlihat admin · {pts.format(notes.length)} catatan</span>
      </div>
      {canEdit && <NoteForm key={round} memberId={memberId} body={body} setBody={setBody} touched={touched}
        setTouched={setTouched} onAuth={onAuth} onSaved={() => { setBody(""); setTouched(false); setRound((n) => n + 1); onAdded(); }} />}
      {notes.length === 0 ? <p className="a-sm">Belum ada catatan{canEdit ? ". Tulis catatan pertama, misalnya hasil telepon atau kesepakatan dengan member." : "."}</p> : (
        <ol className="lk-notes">
          {notes.map((n) => (
            <li key={n.id}>
              <p>{n.body}</p>
              <span className="a-sm">{n.created_by.name} · {fdt(n.created_at)}</span>
            </li>
          ))}
        </ol>
      )}
    </section>
  );
}

// Satu formulir per kiriman (key berganti setelah tersimpan) agar Idempotency-Key baru untuk catatan berikutnya.
function NoteForm({ memberId, body, setBody, touched, setTouched, onAuth, onSaved }: {
  memberId: string; body: string; setBody: (v: string) => void; touched: boolean; setTouched: (v: boolean) => void;
  onAuth: (e: unknown) => boolean; onSaved: () => void;
}) {
  const { send, sending, error, fields } = useSubmit(`/api/bff/members/${memberId}/notes`, onAuth);
  const n = body.trim().length;
  const err = fields.body ?? (touched && n === 0 ? "REQUIRED" : n > NOTE_MAX ? "TOO_LONG" : undefined);
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setTouched(true);
    if (n === 0 || n > NOTE_MAX) return;
    const r = await send({ body: body.trim() });
    if (r.ok) onSaved();
  }
  return (
    <form className="lk-noteform" onSubmit={submit}>
      {error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{error}</span></div>}
      <label htmlFor="mn-body" className="sr-only">Catatan baru</label>
      <div className={"a-in area" + (err ? " err" : "")}>
        <textarea id="mn-body" value={body} maxLength={NOTE_MAX} rows={3} placeholder="Tulis catatan untuk admin lain…"
          onChange={(e) => setBody(e.target.value)} />
      </div>
      <div className="lk-noteft">
        <Hint code={err} text="Catatan tidak bisa diubah atau dihapus. Koreksi ditulis sebagai catatan baru." />
        <span className="a-sm">{n}/{NOTE_MAX}</span>
        <button type="submit" className="a-btn pri sm" disabled={sending}>{sending ? "Menyimpan…" : "Simpan catatan"}</button>
      </div>
    </form>
  );
}
