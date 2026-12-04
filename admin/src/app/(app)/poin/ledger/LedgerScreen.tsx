"use client";

// A-17 Ledger poin (dokumen 46). Catatan mutasi poin yang tidak bisa diubah (TD-08); hanya lihat.
// Data: GET /admin/point-ledger. Tautan dari detail member membawa member_id dan nama member.
import { useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { useScope, useScopeDatabases } from "@/components/Shell";
import { FilterSelect, type Option, today } from "../../accurate/common";
import { presetRange } from "../../_overview/OverviewScreen";
import { type Period, PeriodPicker } from "../../_lengkap/period";
import { ENTRY, ErrorCard, Empty, type LedgerRow, LedgerTable, type PageMeta, SearchBox, SOURCE, TableFoot, useDebounced, useFetch } from "../../_lengkap/shared";

type Res = { data: LedgerRow[]; meta: PageMeta };
const PAGE_SIZE = 50;
const ENTRY_OPTS: Option<string>[] = [["", "Semua"], ...Object.entries(ENTRY).map(([k, v]) => [k, v] as Option<string>)];
const SOURCE_OPTS: Option<string>[] = [["", "Semua"], ...Object.entries(SOURCE).map(([k, v]) => [k, v] as Option<string>)];

export function LedgerScreen({ canDOs, initialMember }: { canDOs: boolean; initialMember: { id: string; name: string } | null }) {
  const scope = useScope();
  const dbs = useScopeDatabases();
  const [member, setMember] = useState(initialMember);
  const [db, setDb] = useState("");
  const [entry, setEntry] = useState("");
  const [source, setSource] = useState("");
  const [period, setPeriod] = useState<Period>("ALL");
  const [custom, setCustom] = useState<[string, string] | null>(null);
  const t = today();
  const [from, to] = period === "ALL" ? ["", ""] : period === "CUSTOM" && custom ? custom : presetRange(period === "CUSTOM" ? "30" : period, t);
  const [typed, setTyped] = useState("");
  const q = useDebounced(typed);
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  useEffect(() => setDb(scope ?? ""), [scope]);
  useEffect(() => setPage(1), [member, db, entry, source, from, to, q]);

  const url = useMemo(() => {
    if (from && to && to < from) return null;
    const u = new URLSearchParams({ page: String(page), page_size: String(PAGE_SIZE) });
    if (member) u.set("member_id", member.id);
    if (db) u.set("database_id", db);
    if (entry) u.set("entry_type", entry);
    if (source) u.set("source_type", source);
    if (from) u.set("from", from);
    if (to) u.set("to", to);
    if (q) u.set("q", q);
    return `/api/bff/point-ledger?${u}`;
  }, [member, db, entry, source, from, to, q, page]);
  const { data, error, busy } = useFetch<Res>(url, reload);
  const rows = data?.data ?? [];
  const dbOpts = useMemo<Option<string>[]>(() => [["", "Semua"], ...dbs.map((d) => [d.database_id, d.name] as Option<string>)], [dbs]);

  return (
    <div className="lk">
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Ledger poin</h1>
          <p className="a-sm">Setiap perubahan poin tercatat di sini dan tidak bisa diubah atau dihapus. Koreksi selalu dicatat sebagai baris baru.</p>
        </div>
      </div>

      {member && (
        <div className="a-fchip lk-chip"><Icon id="i-user" />Member: <b>{member.name}</b>
          <button type="button" className="a-clear" aria-label="Hapus filter member" onClick={() => setMember(null)}><Icon id="i-x" /></button></div>
      )}

      <div className="a-filters lk-bar">
        <SearchBox value={typed} onChange={setTyped} placeholder="Cari member, No. Member, No. Faktur, atau dokumen" width={300} />
        <FilterSelect label="Perusahaan" value={db} options={dbOpts} onChange={setDb} />
        <FilterSelect label="Jenis" value={entry} options={ENTRY_OPTS} onChange={setEntry} />
        <FilterSelect label="Sumber" value={source} options={SOURCE_OPTS} onChange={setSource} />
        <PeriodPicker allowAll preset={period} from={from || t} to={to || t} onPreset={setPeriod}
          onRange={(r) => { setCustom(r); setPeriod("CUSTOM"); }} />
      </div>

      {error ? <ErrorCard title="Ledger poin tidak bisa dimuat" text={error} onRetry={() => setReload((n) => n + 1)} /> : (
        <div className="a-card lk-card">
          <div className="a-tbl-wrap">
            <LedgerTable rows={rows} canDOs={canDOs} loading={!data} />
            {data && rows.length === 0 && <Empty icon="i-wallet" title="Tidak ada mutasi poin dengan filter ini" />}
          </div>
          <TableFoot meta={data?.meta ?? null} shown={rows.length} busy={busy} onPage={setPage} unit="mutasi" />
        </div>
      )}
    </div>
  );
}
