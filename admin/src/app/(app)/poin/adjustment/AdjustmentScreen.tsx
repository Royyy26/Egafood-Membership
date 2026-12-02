"use client";

// A-18 Adjustment & bonus (dokumen 46). Tab Riwayat: baris ledger bersumber adjustment manual atau bonus.
// Tab Pengajuan: approval adjustment (DO_POINT_ADJUSTMENT dari Monitoring DO, POINT_ADJUSTMENT umum).
// Membuat adjustment umum dan bonus belum tersedia: ambang dan aturannya belum diputuskan (OBD-13, OBD-23).
import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { type CompanyRef, fdt } from "../../accurate/common";
import { approvalHref } from "../common";
import { ErrorCard, Empty, type LedgerRow, LedgerTable, type PageMeta, PendingAction, pts, TableFoot, useFetch } from "../../_lengkap/shared";
import { SkeletonRows } from "@/components/ui";

type Approval = {
  id: string; action_type: string; status: string; summary: string; company: CompanyRef | null;
  maker: { name: string }; checker: { name: string } | null; created_at: string; decided_at: string | null;
};
const APPROVAL_ST: Record<string, [string, string]> = {
  PENDING: ["wait", "Menunggu"], EXECUTED: ["ok", "Disetujui"], REJECTED: ["err", "Ditolak"], CANCELLED: ["neu", "Dibatalkan"],
};
const TYPE: Record<string, string> = { DO_POINT_ADJUSTMENT: "Adjustment DO", POINT_ADJUSTMENT: "Adjustment umum" };
const PAGE_SIZE = 25;

function Approvals() {
  const [type, setType] = useState("DO_POINT_ADJUSTMENT");
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  useEffect(() => setPage(1), [type]);
  const { data, error, busy } = useFetch<{ data: Approval[]; meta: PageMeta }>(
    `/api/bff/approvals?tab=HISTORY&action_type=${type}&page=${page}&page_size=${PAGE_SIZE}`, reload);
  const pending = useFetch<{ data: Approval[]; meta: PageMeta }>(`/api/bff/approvals?status=PENDING&action_type=${type}&page_size=100`, reload);
  const rows = useMemo(() => [...(pending.data?.data ?? []), ...(data?.data ?? []).filter((a) => a.status !== "PENDING")], [data, pending.data]);
  return (
    <>
      <div className="a-tabs lk-subtabs" role="tablist" aria-label="Jenis adjustment">
        {Object.entries(TYPE).map(([k, l]) => <button key={k} type="button" role="tab" aria-selected={type === k} onClick={() => setType(k)}>{l}</button>)}
      </div>
      {error ? <ErrorCard title="Pengajuan tidak bisa dimuat" text={error} onRetry={() => setReload((n) => n + 1)} /> : (
        <div className="a-card lk-card">
          <div className="a-tbl-wrap">
            <table className="a-tbl lk-tbl">
              <thead><tr><th style={{ width: 150 }}>Diajukan</th><th>Ringkasan</th><th>Perusahaan</th><th>Pengaju</th><th>Status</th><th /></tr></thead>
              <tbody>
                {!data && <SkeletonRows cols={6} label="Memuat pengajuan…" />}
                {rows.map((a) => {
                  const [cls, label] = APPROVAL_ST[a.status] ?? ["neu", a.status];
                  return (
                    <tr key={a.id}>
                      <td className="nw">{fdt(a.created_at)}</td>
                      <td>{a.summary}</td>
                      <td>{a.company?.name ?? "—"}</td>
                      <td>{a.maker.name}</td>
                      <td><span className={`a-st ${cls}`}>{label}</span>{a.checker && <span className="sub">oleh {a.checker.name}</span>}</td>
                      <td className="n"><Link className="a-btn gho sm" href={approvalHref(a.id)}>Buka</Link></td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
            {data && rows.length === 0 && <Empty icon="i-sliders" title="Belum ada pengajuan adjustment jenis ini" />}
          </div>
          <TableFoot meta={data?.meta ?? null} shown={(data?.data ?? []).length} busy={busy} onPage={setPage} unit="pengajuan" />
        </div>
      )}
    </>
  );
}

function History({ canDOs }: { canDOs: boolean }) {
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  const { data, error, busy } = useFetch<{ data: LedgerRow[]; meta: PageMeta }>(
    `/api/bff/point-ledger?source_type=MANUAL_ADJUSTMENT,BONUS&page=${page}&page_size=${PAGE_SIZE}`, reload);
  const rows = data?.data ?? [];
  const sum = rows.reduce((a, r) => a + r.points, 0);
  if (error) return <ErrorCard title="Riwayat adjustment tidak bisa dimuat" text={error} onRetry={() => setReload((n) => n + 1)} />;
  return (
    <div className="a-card lk-card">
      <div className="a-tbl-wrap">
        <LedgerTable rows={rows} canDOs={canDOs} loading={!data} />
        {data && rows.length === 0 && <Empty icon="i-sliders" title="Belum ada adjustment atau bonus" text="Adjustment yang disetujui muncul di sini sebagai baris ledger." />}
      </div>
      {rows.length > 0 && <p className="a-xs lk-note">Jumlah di halaman ini: <b>{(sum > 0 ? "+" : "") + pts.format(sum)}</b> poin.</p>}
      <TableFoot meta={data?.meta ?? null} shown={rows.length} busy={busy} onPage={setPage} unit="baris" />
    </div>
  );
}

export function AdjustmentScreen({ canLedger, canApprovals, canDOs }: { canLedger: boolean; canApprovals: boolean; canDOs: boolean }) {
  const tabs = [canLedger && ["HIST", "Riwayat"], canApprovals && ["APPR", "Pengajuan"]].filter(Boolean) as [string, string][];
  const [tab, setTab] = useState(tabs[0]?.[0] ?? "");
  return (
    <div className="lk">
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Adjustment &amp; bonus</h1>
          <p className="a-sm">Koreksi poin manual dan bonus. Setiap adjustment butuh persetujuan admin kedua (maker-checker) dan tercatat di ledger.</p>
        </div>
        <div className="a-acts">
          <button type="button" className="a-btn pri" disabled title="Menunggu keputusan aturan adjustment umum dan bonus"><Icon id="i-plus" />Buat adjustment</button>
        </div>
      </div>
      <PendingAction>
        Adjustment yang terikat DO sudah bisa diajukan dari detail DO di <Link href="/transaksi/do">Monitoring DO</Link>. Adjustment umum (tanpa DO) dan bonus menunggu keputusan ambang dan aturannya (dokumen 46 keputusan L-5).
      </PendingAction>
      {tabs.length > 1 && (
        <div className="a-tabs lk-tabs" role="tablist" aria-label="Tampilan">
          {tabs.map(([k, l]) => <button key={k} type="button" role="tab" aria-selected={tab === k} onClick={() => setTab(k)}>{l}</button>)}
        </div>
      )}
      {tab === "HIST" && <History canDOs={canDOs} />}
      {tab === "APPR" && <Approvals />}
      {tabs.length === 0 && <div className="a-card"><Empty icon="i-lock" title="Anda belum punya izin melihat ledger poin atau approval" /></div>}
    </div>
  );
}
