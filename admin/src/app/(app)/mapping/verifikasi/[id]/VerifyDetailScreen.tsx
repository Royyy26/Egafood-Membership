"use client";

// A-03.2–A-03.9 Detail pengajuan: perbandingan data member dengan customer Accurate baris demi baris, bukti foto,
// pemeriksaan otomatis, dan dampak jika disetujui. Setelah keputusan, halaman membuka pengajuan berikutnya di
// antrean (A-03.7). Semua aturan (ambang klaim, HP bersama, masa klaim) dihitung backend; layar hanya menampilkan.
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { useCrumb } from "@/components/Shell";
import { request } from "@/lib/client/api";
import { EmptyCard, errText, fdt, fdty, useAuthFail, useToast } from "../../../accurate/common";
import { DO_BASE, type DOSummary, fday, fpts } from "../../../transaksi/common";
import { useCategoryNames } from "@/lib/client/categories";
import {
  BLOCKING, carryToast, checkText, fwait, type ListPage, MAP_BASE, type MappingDetail, mapErr, METHOD, notifyMappings, STATUS,
  takeToast,
} from "../common";
import { ApproveDialog, EvidenceDialog, RejectDialog, RequestDocsDialog, UnlinkDialog } from "./dialogs";
import { SkeletonPage } from "@/components/ui";

export type DetailCan = { decide: boolean; unlink: boolean; dos: boolean; approvals: boolean };
type DialogKind = "approve" | "reject" | "docs" | "unlink" | { evidence: number };
const QUEUE = new Set(["PENDING_VERIFICATION", "WAITING_MEMBER_DOCUMENT"]);

function Mark({ t }: { t: "ok" | "wait" | "err" | "info" }) {
  const icon = { ok: "i-check", wait: "i-alert", err: "i-x", info: "i-info" }[t];
  const label = { ok: "Cocok", wait: "Perlu dicek", err: "Gagal", info: "Informasi" }[t];
  return <span className={"v-mk " + (t === "info" ? "inf" : t)} role="img" aria-label={label}><Icon id={icon} /></span>;
}

export function VerifyDetailScreen({ id, can }: { id: string; can: DetailCan }) {
  const CATEGORY = useCategoryNames();
  const router = useRouter();
  const fail = useAuthFail();
  const [toastEl, setToast] = useToast();
  const [d, setD] = useState<MappingDetail | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [reload, setReload] = useState(0);
  const [queue, setQueue] = useState<string[] | null>(null);
  const [dos, setDos] = useState<DOSummary[] | null>(null);
  const [dialog, setDialog] = useState<DialogKind | null>(null);
  useCrumb(d ? d.member.name : null);

  useEffect(() => {
    const t = takeToast();
    if (t) setToast({ text: t });
  }, [id, setToast]);

  useEffect(() => {
    let live = true;
    setError(null);
    request<{ data: MappingDetail }>("GET", `${MAP_BASE}/${id}`)
      .then((r) => { if (live) setD(r.data); })
      .catch((e) => { if (live && !fail(e)) setError(errText(e)); });
    return () => { live = false; };
  }, [id, reload, fail]);

  // Urutan antrean untuk "n dari N" dan pengajuan berikutnya (urut terlama dulu, sama dengan A-03.1).
  const status = d?.status;
  useEffect(() => {
    if (!status || !QUEUE.has(status)) { setQueue(null); return; }
    let live = true;
    request<ListPage>("GET", `${MAP_BASE}?status=${status}&sort=OLDEST&page_size=100`)
      .then((r) => { if (live) setQueue(r.data.map((x) => x.id)); })
      .catch(() => undefined);
    return () => { live = false; };
  }, [status, reload]);

  // DO customer ini yang belum diklaim (hanya bila admin boleh melihat DO). Pencarian backend memakai kata kunci,
  // jadi hasil disaring lagi ke customer dan perusahaan yang persis sama.
  const custNo = d?.accurate_data?.customer_no ?? null;
  const dbId = d?.company.database_id;
  useEffect(() => {
    if (!can.dos || !custNo || !dbId) { setDos(null); return; }
    let live = true;
    const u = new URLSearchParams({ q: custNo, database_id: dbId, point_status: "UNCLAIMED", page_size: "50" });
    request<{ data: DOSummary[] }>("GET", `${DO_BASE}?${u}`)
      .then((r) => { if (live) setDos(r.data.filter((x) => x.customer_no === custNo && x.company.database_id === dbId)); })
      .catch(() => { if (live) setDos(null); });
    return () => { live = false; };
  }, [can.dos, custNo, dbId, reload]);

  const pos = queue ? queue.indexOf(id) : -1;
  const goNext = useCallback((text: string) => {
    notifyMappings();
    const rest = (queue ?? []).filter((x) => x !== id);
    const next = pos >= 0 ? (queue ?? [])[pos + 1] ?? rest[pos - 1] ?? rest[0] : rest[0];
    if (next) {
      carryToast(text);
      router.push(`/mapping/verifikasi/${next}`);
    } else {
      carryToast(text);
      router.push("/mapping/verifikasi");
    }
  }, [queue, pos, id, router]);

  const close = useCallback(() => setDialog(null), []);
  const checks = useMemo(() => (d?.checks ?? []).map((c) => ({ c, t: checkText(c.code, c.result) })).filter((x) => x.t), [d]);

  if (error) {
    return (
      <div className="m-page">
        <Link href="/mapping/verifikasi" className="v-back"><Icon id="i-chev-l" />Antrean verifikasi</Link>
        <EmptyCard icon="i-alert" title="Pengajuan tidak bisa dimuat" text={error}>
          <div className="a-acts"><button type="button" className="a-btn sec" onClick={() => setReload((n) => n + 1)}><Icon id="i-refresh" />Coba lagi</button></div>
        </EmptyCard>
      </div>
    );
  }
  if (!d) return <div className="m-page"><SkeletonPage label="Memuat pengajuan…" /></div>;

  const st = STATUS[d.status];
  const acc = d.accurate_data;
  const check = (code: string) => d.checks.find((c) => c.code === code)?.result;
  const phone = check("PHONE_MATCH");
  const shared = check("SHARED_PHONE") === "WARN";
  const stale = check("DATA_STALE") === "WARN";
  const pending = d.pending_approvals;
  // Menunggu dokumen bukan alasan blokir yang perlu dijelaskan: setelah dokumen masuk, pengajuan kembali ke antrean.
  const blocks = d.blocking_reasons.filter((b) => !(b === "STATUS_NOT_PENDING" && d.status === "WAITING_MEMBER_DOCUMENT"));
  const blocked = blocks.length > 0;
  const backHref = d.status === "WAITING_MEMBER_DOCUMENT" ? "/mapping/verifikasi?tab=WAITING_MEMBER_DOCUMENT" : "/mapping/verifikasi";
  const canAct = can.decide && pending.length === 0;
  // F-9 (dokumen 47): alasan tombol keputusan nonaktif.
  const actWhy = pending.length > 0 ? "Masih ada pengajuan approval untuk mapping ini. Tunggu sampai diputuskan." : undefined;
  const approveWhy = actWhy ?? (blocked ? "Lihat alasannya di bagian Kenapa tidak bisa disetujui." : undefined);
  const imp = d.impact;
  const who = d.customer_no ?? acc?.customer_no ?? acc?.name ?? "customer";
  const shop = d.member_data.company_name ?? d.member.name;

  const cmpRows: [string, React.ReactNode, React.ReactNode | null, "ok" | "wait" | "err" | "info"][] = [
    ["No. Pelanggan",
      d.customer_no ? <>{d.customer_no}<span className="sub">{d.match_method === "MANUAL" ? "diketik member" : "dari pencocokan"}</span></> : "—",
      acc?.customer_no ? <span className="a-mono">{acc.customer_no}</span> : null,
      d.customer_no && acc?.customer_no && d.customer_no.trim().toUpperCase() === acc.customer_no.trim().toUpperCase() ? "ok" : "info"],
    ["Nama toko",
      <>{d.member_data.company_name ?? d.member.name}{d.member_data.pic_name && <span className="sub">PIC: {d.member_data.pic_name}</span>}</>,
      acc?.name ?? null, "info"],
    ["No. HP", <>{d.member_data.phone_masked}<span className="sub">terverifikasi OTP</span></>, acc?.phone_masked ?? null,
      phone === "PASS" ? "ok" : phone ? "wait" : "info"],
    ["Kategori", <>{CATEGORY[d.member.category] ?? d.member.category}<span className="sub">dipilih member</span></>, acc?.category_name ?? null, "info"],
    ["Alamat", d.member_data.address ?? "—", acc?.address ?? null, "info"],
    ["Status", <>Diajukan {fdty(d.submitted_at)}</>,
      acc ? <>{acc.suspended ? "Disuspend" : "Tidak disuspend"}{stale && <span className="sub">per {fdty(acc.data_as_of)}</span>}</> : null,
      acc ? (acc.suspended ? "wait" : "ok") : "info"],
  ];

  return (
    <div className="m-page pt0">
      <Link href={backHref} className="v-back"><Icon id="i-chev-l" />Antrean verifikasi</Link>
      <div className="a-pagehd mb12">
        <div className="t">
          <div style={{ display: "flex", alignItems: "center", gap: 10 }}>
            <h1 className="a-h1">{d.member.name}</h1>
            <span className={"a-st " + st[0]}><Icon id={st[1]} />{st[2]}</span>
          </div>
          <p className="a-sm">
            Jalur {METHOD[d.match_method] ?? d.match_method}{d.evidence.length > 0 && " + foto dokumen"} · diajukan {fdty(d.submitted_at)}
            {d.status === "PENDING_VERIFICATION" && <> · menunggu {fwait(d.submitted_at)}</>}
            {d.no_response && <> · <b>tidak ada balasan</b> atas permintaan dokumen</>}
          </p>
        </div>
        {queue && pos >= 0 && (
          <div className="v-pager">
            <span>{pos + 1} dari {queue.length}</span>
            <button type="button" className="a-btn sec ico sm" aria-label="Pengajuan sebelumnya" disabled={pos <= 0}
              onClick={() => router.push(`/mapping/verifikasi/${queue[pos - 1]}`)}><Icon id="i-chev-l" /></button>
            <button type="button" className="a-btn sec ico sm" aria-label="Pengajuan berikutnya" disabled={pos >= queue.length - 1}
              onClick={() => router.push(`/mapping/verifikasi/${queue[pos + 1]}`)}><Icon id="i-chev-r" /></button>
          </div>
        )}
      </div>

      <div className="v-grid">
        <div className="v-left">
          {stale && acc && (
            <div className="a-note err"><Icon id="i-wifi-off" />
              <span><b>Sinkron {d.company.name} gagal.</b> Data customer di bawah dari sinkron terakhir yang berhasil, {fdty(acc.data_as_of)}.{" "}
                <Link href="/accurate/log-sinkron" className="nlink">Lihat log sinkron</Link></span>
            </div>
          )}
          {d.status === "WAITING_MEMBER_DOCUMENT" && (
            <div className="a-note info"><Icon id="i-doc" />
              <span><b>Menunggu dokumen dari member sampai {fdty(d.document_due_at)}.</b>{d.document_request_message && <> Pesan: &quot;{d.document_request_message}&quot;</>} Lewat batas itu, pengajuan kembali ke antrean dengan penanda &quot;Tidak ada balasan&quot;.</span>
            </div>
          )}

          <div className="a-card">
            <div className="v-hd"><h2 className="a-h3">Perbandingan data</h2><span className="a-xs">Data Accurate hanya baca</span></div>
            {acc ? (
              <table className="v-cmp">
                <thead>
                  <tr>
                    <th></th>
                    <th>Member (aplikasi)<small>Diisi member</small></th>
                    <th>Customer Accurate<small><span className="a-co"><Icon id="i-building" /><span>{d.company.name}</span></span><span>· data {fdt(acc.data_as_of)}</span></small></th>
                    <th></th>
                  </tr>
                </thead>
                <tbody>
                  {cmpRows.map(([k, m, a, mk]) => (
                    <tr key={k}>
                      <td>{k}</td>
                      <td>{m}</td>
                      <td className={"acc" + (a == null ? " empty" : "")}>{a ?? "Kosong"}</td>
                      <td className="m"><Mark t={mk} /></td>
                    </tr>
                  ))}
                  {d.member_data.note && (
                    <tr><td>Catatan</td><td colSpan={3}>{d.member_data.note}</td></tr>
                  )}
                </tbody>
              </table>
            ) : (
              <div className="a-empty p24">
                <h3>Customer tidak ada di data sinkron</h3>
                <p>Data customer {d.customer_no ?? ""} di {d.company.name} belum tersedia. Periksa log sinkron perusahaan ini.</p>
              </div>
            )}
          </div>

          {d.evidence.length > 0 && (
            <div className="a-card">
              <div className="v-hd"><h2 className="a-h3">Bukti dari member</h2><span className="a-xs">Klik foto untuk memperbesar · setiap akses tercatat di audit log</span></div>
              <div className="v-docs">
                {d.evidence.map((e, i) => (
                  <div className="v-doc" key={e.id}>
                    <button type="button" aria-label={`Perbesar foto ${i + 1}`} onClick={() => setDialog({ evidence: i })}>
                      <img src={`/api/evidence/${e.id}`} alt={`Bukti ${i + 1} dari member`} loading="lazy" />
                    </button>
                    <div className="cap"><Icon id="i-doc" />Foto {i + 1}{e.submission_round > 1 && ` · kiriman ke-${e.submission_round}`}</div>
                  </div>
                ))}
              </div>
            </div>
          )}

          {dos && (
            <div className="a-card">
              <div className="v-hd"><h2 className="a-h3">Faktur belum diklaim</h2><span className="a-xs">{fpts(dos.length)} faktur · {acc?.customer_no}</span></div>
              {dos.length === 0 ? (
                <p className="a-sm" style={{ padding: "12px 16px", margin: 0 }}>Customer ini tidak punya faktur yang belum diklaim.</p>
              ) : (
                <div className="v-dos pt8">
                  <table><tbody>
                    {dos.slice(0, 10).map((x) => (
                      <tr key={x.id}>
                        <td><Link href={`/transaksi/do/${x.id}`}><span className="a-mono">{x.do_number}</span></Link></td>
                        <td>{fday(x.trans_date)}</td>
                        <td className="n">{x.target_points != null ? `+${fpts(x.target_points)}` : "—"}</td>
                      </tr>
                    ))}
                    {dos.length > 10 && <tr><td colSpan={3} className="a-sm">dan {fpts(dos.length - 10)} lainnya</td></tr>}
                  </tbody></table>
                </div>
              )}
            </div>
          )}

          {d.history.length > 0 && (
            <div className="a-card">
              <div className="v-hd"><h2 className="a-h3">Riwayat</h2></div>
              <ul className="v-hist">
                {d.history.map((h, i) => (
                  <li key={i}>
                    <time dateTime={h.at}>{fdty(h.at)}</time>
                    <span>
                      <b>{STATUS[h.to_status as keyof typeof STATUS]?.[2] ?? h.to_status}</b>{h.actor_name ? ` · ${h.actor_name}` : h.from_status ? " · sistem" : ""}
                      {h.note && <small>{h.note}</small>}
                    </span>
                  </li>
                ))}
              </ul>
            </div>
          )}
        </div>

        <div className="a-card v-dec">
          <div className="v-hd"><h2 className="a-h3">Pemeriksaan otomatis</h2></div>
          <div className="bd">
            {pending.length > 0 && (
              <div className="a-note info" style={{ margin: "8px 0 4px" }}><Icon id="i-shield" />
                <span><b>Menunggu approver kedua.</b> Diajukan {pending[0].maker.name} pada {fdt(pending[0].created_at)}.{" "}
                  {can.approvals && <Link href="/sistem/approval" className="nlink">Buka Approval</Link>}</span>
              </div>
            )}
            {d.status === "PENDING_VERIFICATION" && imp.requires_second_approval && pending.length === 0 && (
              <div className="a-note warn" style={{ margin: "8px 0 4px" }}><Icon id="i-flame" />
                <span><b>Klaim {fpts(imp.claimable_points)} poin</b> di atas ambang di Konfigurasi sistem. Persetujuan Anda diteruskan ke approver kedua (maker-checker).</span>
              </div>
            )}
            {shared && QUEUE.has(d.status) && (
              <div className="a-note warn" style={{ margin: "8px 0 4px" }}><Icon id="i-headset" />
                <span><b>HP ini tercatat di banyak customer.</b> Kemungkinan nomor salesman atau kantor. HP yang cocok bukan bukti kepemilikan.</span>
              </div>
            )}
            <ul className="v-chk">
              {checks.map(({ c, t }) => (
                <li key={c.code}><Mark t={t!.mark} /><span>{t!.mark === "ok" || t!.mark === "info" ? t!.title : <b>{t!.title}</b>}{t!.sub && <small>{t!.sub}</small>}</span></li>
              ))}
            </ul>
            {QUEUE.has(d.status) && (
              <div className="a-sec mt12">
                {blocked ? (
                  <>
                    <span className="a-xs">Kenapa tidak bisa disetujui</span>
                    <ul className="v-imp">
                      {blocks.map((b) => <li key={b}><Icon id="i-alert" /><span>{BLOCKING[b] ?? b}</span></li>)}
                    </ul>
                  </>
                ) : (
                  <>
                    <span className="a-xs">Dampak jika disetujui hari ini</span>
                    <ul className="v-imp">
                      <li><Icon id="i-receipt" /><span><b>{fpts(imp.claimable_delivery_orders)} faktur</b> dalam masa klaim ikut diklaim</span></li>
                      <li><Icon id="i-hourglass" /><span><b>+{fpts(imp.claimable_points)} poin</b> berpindah ke member, lalu mengikuti aturan aktivasi biasa</span></li>
                      {imp.outside_claim_window_delivery_orders > 0 && (
                        <li><Icon id="i-clock" /><span>{fpts(imp.outside_claim_window_delivery_orders)} faktur di luar masa klaim tidak ikut diklaim</span></li>
                      )}
                      <li><Icon id="i-calendar" /><span>Mapping berlaku sejak disetujui. Faktur berikutnya langsung menjadi poin member</span></li>
                    </ul>
                  </>
                )}
              </div>
            )}
          </div>
          <div className="ft">
            {!can.decide && QUEUE.has(d.status) && <p className="why">Anda hanya bisa melihat pengajuan ini.</p>}
            {can.decide && d.status === "PENDING_VERIFICATION" && (shared ? (
              <>
                <button type="button" className="a-btn pri" style={{ width: "100%" }} disabled={!canAct} title={actWhy} onClick={() => setDialog("docs")}><Icon id="i-doc" />Minta dokumen tambahan…</button>
                <div className="row">
                  <button type="button" className="a-btn dan-o" disabled={!canAct} title={actWhy} onClick={() => setDialog("reject")}>Tolak…</button>
                  <button type="button" className="a-btn sec" disabled={!canAct || blocked} title={approveWhy} onClick={() => setDialog("approve")}>Setujui</button>
                </div>
              </>
            ) : (
              <>
                <div className="row">
                  <button type="button" className="a-btn dan-o" disabled={!canAct} title={actWhy} onClick={() => setDialog("reject")}>Tolak…</button>
                  <button type="button" className="a-btn pri" disabled={!canAct || blocked} title={approveWhy} onClick={() => setDialog("approve")}>
                    {imp.requires_second_approval ? "Setujui dan ajukan" : "Setujui"}
                  </button>
                </div>
                <button type="button" className="a-btn gho" style={{ width: "100%" }} disabled={!canAct} title={actWhy} onClick={() => setDialog("docs")}><Icon id="i-doc" />Minta dokumen tambahan…</button>
              </>
            ))}
            {can.decide && d.status === "WAITING_MEMBER_DOCUMENT" && (
              <button type="button" className="a-btn dan-o" style={{ width: "100%" }} disabled={!canAct} title={actWhy} onClick={() => setDialog("reject")}>Tolak…</button>
            )}
            {(d.status === "LINKED" || d.status === "SUSPENDED") && (can.unlink ? (
              <button type="button" className="a-btn dan-o" style={{ width: "100%" }} disabled={pending.length > 0} onClick={() => setDialog("unlink")}>Cabut mapping…</button>
            ) : <p className="why">Mapping ini sudah terhubung.</p>)}
            {(d.status === "REJECTED" || d.status === "UNLINKED") && <p className="why">Keputusan untuk pengajuan ini sudah dibuat.</p>}
          </div>
        </div>
      </div>

      {dialog === "approve" && (
        <ApproveDialog d={d} who={who} shop={shop} onAuth={fail} onClose={close} toText={(e) => mapErr(e, errText)}
          onDone={(queued) => goNext(queued
            ? `Diajukan ke approver kedua. ${who} terhubung setelah disetujui.`
            : `${who} terhubung ke ${shop}. +${fpts(imp.claimable_points)} poin diklaim.`)} />
      )}
      {dialog === "reject" && (
        <RejectDialog d={d} onAuth={fail} onClose={close} toText={(e) => mapErr(e, errText)}
          onDone={() => goNext(`Pengajuan ${d.member.name} ditolak.`)} />
      )}
      {dialog === "docs" && (
        <RequestDocsDialog d={d} onAuth={fail} onClose={close} toText={(e) => mapErr(e, errText)}
          onDone={() => goNext(`Permintaan dokumen dikirim ke ${d.member.name}.`)} />
      )}
      {dialog === "unlink" && (
        <UnlinkDialog d={d} who={who} shop={shop} onAuth={fail} onClose={close} toText={(e) => mapErr(e, errText)}
          onDone={() => { close(); notifyMappings(); setToast({ text: "Pencabutan diajukan ke approver kedua." }); setReload((n) => n + 1); }} />
      )}
      {typeof dialog === "object" && dialog && (
        <EvidenceDialog list={d.evidence} index={dialog.evidence} onIndex={(i) => setDialog({ evidence: i })} onClose={close} />
      )}
      {toastEl}
    </div>
  );
}
