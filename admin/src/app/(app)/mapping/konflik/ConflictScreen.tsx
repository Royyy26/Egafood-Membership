"use client";

// A-10 Konflik & duplikat (dokumen 46). Kasus dihitung dari data mapping yang ada (GET /admin/mapping-duplicates):
//  - Konflik: satu customer Accurate pernah diajukan oleh lebih dari satu member.
//  - Duplikat: satu member punya lebih dari satu customer yang sedang berjalan di perusahaan yang sama.
// Penyelesaian kasus (gabung, pindah kepemilikan) menunggu keputusan aturannya (keputusan L-7).
import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { useScope, useScopeDatabases } from "@/components/Shell";
import { type CompanyRef, fdate, FilterSelect, type Option } from "../../accurate/common";
import { STATUS } from "../verifikasi/common";
import { Empty, ErrorCard, type MemberRef, PendingAction, pts, useFetch } from "../../_lengkap/shared";

type Claim = { mapping_id: string; member: MemberRef; customer_no: string | null; status: keyof typeof STATUS; submitted_at: string; linked_at: string | null };
type Case = {
  kind: "CUSTOMER_MULTI_MEMBER" | "MEMBER_MULTI_CUSTOMER"; company: CompanyRef; customer_no?: string | null;
  customer_name?: string | null; member?: MemberRef; last_activity_at: string; claims: Claim[];
};
const KIND: Record<Case["kind"], [string, string, string]> = {
  CUSTOMER_MULTI_MEMBER: ["Konflik", "err", "Satu customer diajukan oleh lebih dari satu member"],
  MEMBER_MULTI_CUSTOMER: ["Duplikat", "wait", "Satu member punya beberapa customer di perusahaan yang sama"],
};
const KIND_OPTS: Option<string>[] = [["", "Semua"], ["CUSTOMER_MULTI_MEMBER", "Konflik"], ["MEMBER_MULTI_CUSTOMER", "Duplikat"]];

export function ConflictScreen({ canMembers }: { canMembers: boolean }) {
  const scope = useScope();
  const dbs = useScopeDatabases();
  const [db, setDb] = useState("");
  const [kind, setKind] = useState("");
  const [reload, setReload] = useState(0);
  useEffect(() => setDb(scope ?? ""), [scope]);
  const url = useMemo(() => {
    const u = new URLSearchParams();
    if (db) u.set("database_id", db);
    if (kind) u.set("kind", kind);
    return `/api/bff/mapping-duplicates?${u}`;
  }, [db, kind]);
  const { data, error } = useFetch<{ data: Case[] }>(url, reload);
  const rows = data?.data ?? [];
  const dbOpts = useMemo<Option<string>[]>(() => [["", "Semua"], ...dbs.map((d) => [d.database_id, d.name] as Option<string>)], [dbs]);
  const nConf = rows.filter((c) => c.kind === "CUSTOMER_MULTI_MEMBER").length;

  return (
    <div className="lk">
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Konflik &amp; duplikat</h1>
          <p className="a-sm">Kasus yang perlu diperiksa: customer yang diperebutkan beberapa member, dan member yang terhubung ke beberapa customer di perusahaan yang sama (kemungkinan customer ganda di Accurate).</p>
        </div>
      </div>

      {data && (
        <div className="a-card o-kpi lk-kpi3">
          <section><h2>Kasus</h2><span className={"o-big" + (rows.length ? "" : " c-zero")}>{pts.format(rows.length)}</span><span className="o-sub">sesuai filter</span></section>
          <section><h2>Konflik</h2><span className={"o-big" + (nConf ? "" : " c-zero")}>{pts.format(nConf)}</span><span className="o-sub">customer dengan lebih dari satu member</span></section>
          <section><h2>Duplikat</h2><span className={"o-big" + (rows.length - nConf ? "" : " c-zero")}>{pts.format(rows.length - nConf)}</span><span className="o-sub">member dengan beberapa customer</span></section>
        </div>
      )}

      <div className="a-filters lk-bar">
        <FilterSelect label="Perusahaan" value={db} options={dbOpts} onChange={setDb} />
        <FilterSelect label="Jenis" value={kind} options={KIND_OPTS} onChange={setKind} />
      </div>
      <PendingAction>Satu customer hanya bisa dimiliki satu mapping aktif, jadi pengajuan kedua ditolak otomatis (I4a-6). Penyelesaian kasus dari layar ini (pindah kepemilikan, gabung customer) menunggu keputusan aturannya (dokumen 46 keputusan L-7).</PendingAction>

      {error ? <ErrorCard title="Kasus tidak bisa dimuat" text={error} onRetry={() => setReload((n) => n + 1)} />
        : !data ? <div className="a-card o-skel" aria-busy="true"><p className="a-sm">Memuat kasus…</p></div>
          : rows.length === 0 ? (
            <div className="a-card"><Empty title="Tidak ada konflik atau duplikat" text="Setiap customer hanya diajukan oleh satu member, dan tidak ada member dengan customer ganda di perusahaan yang sama." /></div>
          ) : rows.map((c, i) => {
            const [label, cls, desc] = KIND[c.kind];
            return (
              <section key={i} className="a-card lk-case" aria-label={`${label} ${c.company.name}`}>
                <div className="lk-casehd">
                  <span className={`a-st ${cls}`}><Icon id="i-alert" />{label}</span>
                  <b>{c.kind === "CUSTOMER_MULTI_MEMBER" ? (c.customer_name ?? c.customer_no ?? "Customer") : c.member?.name}</b>
                  {c.kind === "CUSTOMER_MULTI_MEMBER" && c.customer_no && <span className="a-mono mu">{c.customer_no}</span>}
                  <span className="a-co"><Icon id="i-building" /><span>{c.company.name}</span></span>
                  <span className="a-sp" />
                  <span className="a-xs mu">{desc}</span>
                </div>
                <table className="a-tbl lk-tbl">
                  <thead><tr><th>Member</th><th>No. Pelanggan</th><th>Status mapping</th><th>Diajukan</th><th /></tr></thead>
                  <tbody>{c.claims.map((x) => {
                    const [scls, icon, slabel] = STATUS[x.status] ?? ["neu", "i-info", x.status];
                    return (
                      <tr key={x.mapping_id}>
                        <td>{canMembers ? <Link href={`/member/${x.member.id}`}>{x.member.name}</Link> : x.member.name}<span className="sub a-mono">{x.member.membership_number}</span></td>
                        <td className="a-mono">{x.customer_no ?? "—"}</td>
                        <td><span className={`a-st ${scls}`}><Icon id={icon} />{slabel}</span></td>
                        <td className="nw">{fdate(x.submitted_at)}</td>
                        <td className="n"><Link className="a-btn gho sm" href={`/mapping/verifikasi/${x.mapping_id}`}>Buka</Link></td>
                      </tr>
                    );
                  })}</tbody>
                </table>
              </section>
            );
          })}
    </div>
  );
}
