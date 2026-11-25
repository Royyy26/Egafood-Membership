"use client";

// A-28 Log & error sinkron: tab Job (satu baris = satu run untuk satu database dan satu jenis data) dan tab Error
// terbuka (satu baris = satu dokumen). Jumlah di tab sama dengan badge sidebar (dokumen 23 §3 butir 17).
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useRef, useState } from "react";
import { Icon } from "@/components/Icon";
import { useScope } from "@/components/Shell";
import { request } from "@/lib/client/api";
import { BASE, errText, SYNC_ERRORS_EVENT, useAuthFail, useToast } from "../common";
import { type ErrorPreset, ErrorsView, RunsView } from "./LogViews";

type Tab = "job" | "error";

/** Jumlah error terbuka (semua database dalam scope, atau satu database). */
export function useOpenErrorCount(db?: string) {
  const [n, setN] = useState<number | null>(null);
  useEffect(() => {
    let live = true;
    const load = () =>
      request<{ meta: { total: number } }>("GET", `${BASE}/sync-errors?limit=1${db ? `&database_id=${db}` : ""}`)
        .then((r) => { if (live) setN(r.meta.total); })
        .catch(() => undefined);
    void load();
    const t = setInterval(load, 60_000); // sama dengan badge sidebar
    window.addEventListener(SYNC_ERRORS_EVENT, load);
    return () => {
      live = false;
      clearInterval(t);
      window.removeEventListener(SYNC_ERRORS_EVENT, load);
    };
  }, [db]);
  return n;
}

export function LogScreen({ canSync, canSyncAll, canViewDO }: { canSync: boolean; canSyncAll: boolean; canViewDO: boolean }) {
  const router = useRouter();
  const fail = useAuthFail();
  const scope = useScope();
  const [toastEl, setToast] = useToast();
  const [tab, setTab] = useState<Tab>("job");
  const [db, setDb] = useState<string | undefined>(undefined);
  const [preset, setPreset] = useState<ErrorPreset | undefined>(undefined);
  const [busy, setBusy] = useState(false);
  const count = useOpenErrorCount();
  const urlDb = useRef<string | null>(null);

  // Tautan dari A-02/A-27: ?database_id=…&tab=error. Database dari tautan berlaku selama kunjungan ini;
  // tanpa itu, filter ikut cakupan perusahaan di top bar.
  useEffect(() => {
    const q = new URLSearchParams(window.location.search);
    urlDb.current = q.get("database_id");
    if (q.get("tab") === "error") setTab("error");
    if (q.toString()) router.replace("/accurate/log-sinkron");
  }, [router]);
  useEffect(() => {
    const d = urlDb.current ?? scope ?? undefined;
    setDb(d);
    setPreset({ db: d, key: Date.now() });
  }, [scope]);

  const showErrors = useCallback((f: { db: string; entity: string }) => {
    setPreset({ db: f.db, entity: f.entity, key: Date.now() });
    setTab("error");
  }, []);

  async function syncAll() {
    setBusy(true);
    try {
      const r = await request<{ data: { queued_databases: number; skipped: { reason: string }[] } }>("POST", `${BASE}/databases/sync-all`);
      const running = r.data.skipped.filter((s) => s.reason === "ALREADY_RUNNING").length;
      const blocked = r.data.skipped.length - running;
      let text = r.data.queued_databases
        ? `Sinkron dimulai untuk ${r.data.queued_databases} database aktif. Run baru muncul di tab Job.`
        : "Tidak ada database yang perlu dimulai.";
      if (running) text += ` ${running} sudah sedang berjalan.`;
      if (blocked) text += ` ${blocked} dilewati karena akun atau lisensinya bermasalah.`;
      setToast({ text });
    } catch (e) {
      if (!fail(e)) setToast({ text: errText(e), err: true });
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <div className="a-pagehd" style={{ marginBottom: 6 }}>
        <div className="t">
          <h1 className="a-h1">Log &amp; error sinkron</h1>
          <p className="a-sm">{tab === "job"
            ? "Setiap baris adalah satu run untuk satu database dan satu jenis data."
            : "Setiap baris adalah satu dokumen dari Accurate yang gagal dibaca atau diproses."}</p>
        </div>
        {canSyncAll && (
          <div className="a-acts">
            <button type="button" className="a-btn pri" onClick={syncAll} disabled={busy}>
              <Icon id="i-refresh" />{busy ? "Memulai…" : "Sinkron semua database aktif"}
            </button>
          </div>
        )}
      </div>
      <div className="a-tabs" role="tablist" style={{ margin: "8px 0 12px" }}>
        <button type="button" role="tab" aria-selected={tab === "job"} onClick={() => setTab("job")}>Job</button>
        <button type="button" role="tab" aria-selected={tab === "error"} onClick={() => setTab("error")}>
          Error terbuka{count != null && <span className="n">{count}</span>}
        </button>
      </div>
      <div role="tabpanel">
        {tab === "job"
          ? <RunsView initialDb={db} onAuth={fail} setToast={setToast} onShowErrors={showErrors} />
          : <ErrorsView preset={preset} canSync={canSync} canViewDO={canViewDO} onAuth={fail} setToast={setToast} />}
      </div>
      {toastEl}
    </>
  );
}
