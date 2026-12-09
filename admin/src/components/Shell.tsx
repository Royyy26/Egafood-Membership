"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { Fragment, createContext, useContext, useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { request } from "@/lib/client/api";
import { locateNav, visibleNav } from "@/lib/nav";
import type { Me } from "@/lib/server/me";

// Cakupan perusahaan yang dipilih di top bar (A-01, dokumen 17 §6.1). null = semua dalam data scope.
// Halaman yang memakai data (mulai I-2) mengirimnya sebagai parameter database_id; backend tetap menolak
// database di luar data scope.
const ScopeContext = createContext<string | null>(null);
export const useScope = () => useContext(ScopeContext);
// Mengganti cakupan dari halaman (mis. klik baris "Per perusahaan" di A-01). null = semua dalam data scope.
const SetScopeContext = createContext<(id: string | null) => void>(() => undefined);
export const useSetScope = () => useContext(SetScopeContext);

// Database dalam data scope admin (dari /me), untuk filter perusahaan di layar.
const DatabasesContext = createContext<Me["data_scope"]["databases"]>([]);
export const useScopeDatabases = () => useContext(DatabasesContext);

// Breadcrumb tambahan dari halaman turunan, mis. nama database di A-27.
const CrumbContext = createContext<(label: string | null) => void>(() => undefined);
export function useCrumb(label: string | null) {
  const set = useContext(CrumbContext);
  useEffect(() => {
    set(label);
    return () => set(null);
  }, [label, set]);
}

// Badge menu dari backend, dalam data scope admin: error sinkron terbuka (dokumen 23 §3 butir 17) dan kasus Perlu
// ditinjau yang terbuka (A-15), dan pengajuan Menunggu saya (A-29). Dimuat ulang tiap menit dan saat layar terkait memberi tahu ada perubahan.
const SYNC_ERRORS_EVENT = "eg:sync-errors";
const REVIEW_EVENT = "eg:review-items";
const APPROVALS_EVENT = "eg:approvals";
const MAPPINGS_EVENT = "eg:mappings";
const REDEMPTIONS_EVENT = "eg:redemptions";
function useCount(enabled: boolean, url: string, pick: (r: never) => number, event: string): number | null {
  const [n, setN] = useState<number | null>(null);
  useEffect(() => {
    if (!enabled) return;
    let live = true;
    const load = () =>
      request<never>("GET", url)
        .then((r) => { if (live) setN(pick(r)); })
        .catch(() => undefined);
    void load();
    const t = setInterval(load, 60_000);
    window.addEventListener(event, load);
    return () => {
      live = false;
      clearInterval(t);
      window.removeEventListener(event, load);
    };
    // pick stabil (didefinisikan di modul)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [enabled, url, event]);
  return n;
}
const pickTotal = (r: { meta: { total: number } }) => r.meta.total;
const pickOpen = (r: { meta: { counts: { ALL: number } } }) => r.meta.counts.ALL;
const pickToDecide = (r: { meta: { counts: { TO_DECIDE: number } } }) => r.meta.counts.TO_DECIDE;
const BADGE_LABEL: Record<string, string> = {
  sync_errors: "error terbuka", review_open: "kasus perlu ditinjau", approvals_to_decide: "pengajuan menunggu keputusan Anda",
  mappings_pending: "pengajuan mapping menunggu verifikasi", redemptions_requested: "redemption diajukan",
};

function useBadges(perms: ReadonlySet<string>): Record<string, number | null> {
  const syncErrors = useCount(perms.has("sync_logs:view"), "/api/bff/integrations/accurate/sync-errors?limit=1",
    pickTotal as (r: never) => number, SYNC_ERRORS_EVENT);
  const review = useCount(perms.has("delivery_orders:view"), "/api/bff/review-items?page_size=1",
    pickOpen as (r: never) => number, REVIEW_EVENT);
  const approvals = useCount(perms.has("approvals:view"), "/api/bff/approvals?tab=TO_DECIDE&page_size=1",
    pickToDecide as (r: never) => number, APPROVALS_EVENT);
  // A-03: badge = antrean Menunggu verifikasi; hilang saat nol (A-03.10).
  const mappings = useCount(perms.has("mappings:view"), "/api/bff/customer-mappings?page_size=1",
    pickTotal as (r: never) => number, MAPPINGS_EVENT);
  // A-05: badge = redemption Diajukan; hilang saat nol (A-05.12).
  const redemptions = useCount(perms.has("redemptions:view"), "/api/bff/redemptions?status=REQUESTED&page_size=1",
    pickTotal as (r: never) => number, REDEMPTIONS_EVENT);
  return { sync_errors: syncErrors, review_open: review, approvals_to_decide: approvals, mappings_pending: mappings,
    redemptions_requested: redemptions };
}

const RAIL_KEY = "eg_rail";
const SCOPE_KEY = "eg_scope";

function initials(name: string) {
  return name.split(/\s+/).filter(Boolean).slice(0, 2).map((w) => w[0]!.toUpperCase()).join("") || "?";
}

export function Shell({ me, children }: { me: Me; children: React.ReactNode }) {
  const pathname = usePathname();
  const router = useRouter();
  const perms = useMemo(() => new Set(me.permissions), [me.permissions]);
  const nav = useMemo(() => visibleNav(perms), [perms]);
  const here = locateNav(pathname);
  const badges = useBadges(perms);
  const [crumb, setCrumb] = useState<string | null>(null);

  const [rail, setRail] = useState(false);
  const [open, setOpen] = useState<string | undefined>(here?.group.label);
  const [menu, setMenu] = useState<"scope" | "user" | null>(null);
  const [scope, setScope] = useState<string | null>(null);
  const [leaving, setLeaving] = useState(false);

  const dbs = me.data_scope.databases;
  useEffect(() => {
    setRail(localStorage.getItem(RAIL_KEY) === "1");
    const saved = localStorage.getItem(SCOPE_KEY);
    // Pilihan tersimpan hanya dipakai bila masih dalam data scope admin.
    setScope(saved && dbs.some((d) => d.database_id === saved) ? saved : null);
  }, [dbs]);

  useEffect(() => setOpen(here?.group.label), [here?.group.label]);

  useEffect(() => {
    if (!menu) return;
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && setMenu(null);
    const onClick = (e: MouseEvent) => {
      if (!(e.target as HTMLElement).closest("[data-pop]")) setMenu(null);
    };
    document.addEventListener("keydown", onKey);
    document.addEventListener("mousedown", onClick);
    return () => {
      document.removeEventListener("keydown", onKey);
      document.removeEventListener("mousedown", onClick);
    };
  }, [menu]);

  function toggleRail() {
    setRail((r) => {
      localStorage.setItem(RAIL_KEY, r ? "0" : "1");
      return !r;
    });
  }

  function pickScope(id: string | null) {
    setScope(id);
    if (id) localStorage.setItem(SCOPE_KEY, id);
    else localStorage.removeItem(SCOPE_KEY);
    setMenu(null);
  }

  async function logout() {
    setLeaving(true);
    await request("POST", "/api/auth/logout").catch(() => undefined);
    router.replace("/masuk");
    router.refresh();
  }

  const allLabel = me.data_scope.all_databases ? "Semua perusahaan" : "Semua dalam cakupan";
  const scopeLabel = scope ? dbs.find((d) => d.database_id === scope)?.name ?? allLabel : allLabel;
  const role = me.roles.join(", ") || "Tanpa role";

  return (
    <ScopeContext.Provider value={scope}>
    <SetScopeContext.Provider value={pickScope}>
    <DatabasesContext.Provider value={dbs}>
    <CrumbContext.Provider value={setCrumb}>
      <div className={"a-app shell" + (rail ? " rail" : "")}>
        <aside className="a-side">
          <div className="a-brand">
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img src="/egavaganza-mark.svg" alt="Ega Vaganza" />
            <span><b>Ega Vaganza</b><small>Admin · Loyalitas</small></span>
          </div>
          <nav className="a-nav" aria-label="Menu utama">
            {nav.map((g, gi) => {
              // RD-4 (dokumen 47): judul kelompok saat kelompok berganti.
              const sec = g.section && g.section !== nav[gi - 1]?.section
                ? <span className="sec" key={"s-" + g.section}>{g.section}</span> : null;
              if (!g.items) {
                return (
                  <Fragment key={g.label}>{sec}<Link href={g.href!} className="g" aria-current={here?.group === g ? "page" : undefined} title={rail ? g.label : undefined}>
                    <Icon id={g.icon} />
                    <span className="lbl">{g.label}</span>
                  </Link></Fragment>
                );
              }
              const isOpen = open === g.label;
              return (
                <div key={g.label}>
                  {sec}
                  <button type="button" className="g" aria-expanded={isOpen} title={rail ? g.label : undefined}
                    onClick={() => {
                      if (rail) {
                        setRail(false);
                        localStorage.setItem(RAIL_KEY, "0");
                        setOpen(g.label);
                      } else setOpen(isOpen ? undefined : g.label);
                    }}>
                    <Icon id={g.icon} />
                    <span className="lbl">{g.label}</span>
                    {(() => {
                      const sum = g.items.reduce((a, it) => a + (it.badge ? badges[it.badge] ?? 0 : 0), 0);
                      return sum > 0 ? <span className={"a-cnt" + (isOpen ? "" : " mute")} aria-label={`${sum} perlu perhatian`}>{sum}</span> : null;
                    })()}
                    <Icon id={isOpen ? "i-chev-u" : "i-chev-d"} className="chev" />
                  </button>
                  {isOpen && g.items.map((it) => {
                    const n = it.badge ? badges[it.badge] : null;
                    return (
                      <Link key={it.href} href={it.href} className="it" aria-current={here?.item?.href === it.href ? "page" : undefined}>
                        <span className="lbl">{it.label}</span>
                        {!!n && <span className="a-cnt" aria-label={`${n} ${BADGE_LABEL[it.badge!]}`}>{n}</span>}
                      </Link>
                    );
                  })}
                </div>
              );
            })}
          </nav>
          <div className="a-side-ft">
            <button type="button" className="g" onClick={toggleRail} aria-label={rail ? "Lebarkan menu" : "Ciutkan menu"}>
              <Icon id="i-chev-l" size="md" />
              <span className="lbl">Ciutkan menu</span>
            </button>
          </div>
        </aside>

        <div className="a-main">
          <header className="a-top">
            <button type="button" className="a-btn gho ico" onClick={toggleRail} aria-label="Buka atau ciutkan menu">
              <Icon id="i-menu" size="md" />
            </button>
            <div className="a-crumb">
              {here?.item && crumb ? (
                <>
                  <span>{here.group.label}</span>
                  <Icon id="i-chev-r" />
                  <Link href={here.item.href}>{here.item.label}</Link>
                  <Icon id="i-chev-r" />
                  <b>{crumb}</b>
                </>
              ) : here?.item ? (
                <>
                  <span>{here.group.label}</span>
                  <Icon id="i-chev-r" />
                  <b>{here.item.label}</b>
                </>
              ) : (
                <b>{here?.group.label ?? "Web admin"}</b>
              )}
            </div>
            <span className="a-sp" />

            <div data-pop>
              <button type="button" className="a-scope" aria-haspopup="menu" aria-expanded={menu === "scope"}
                onClick={() => setMenu(menu === "scope" ? null : "scope")}>
                <Icon id="i-building" size="sm" />
                {scopeLabel}
                <Icon id="i-chev-d" size="sm" />
              </button>
              {menu === "scope" && (
                <div className="a-menu pop" role="menu" style={{ right: 0, width: 300 }}>
                  <div className="mh">Cakupan data</div>
                  <button type="button" className="mi" role="menuitemradio" aria-checked={scope === null} onClick={() => pickScope(null)}>
                    <Icon id="i-grid" />
                    <span className="tx">{allLabel}<small>Gabungan semua database dalam cakupan Anda</small></span>
                    {scope === null && <Icon id="i-check" className="ck" />}
                  </button>
                  {dbs.length > 0 && <hr />}
                  {dbs.map((d) => (
                    <button key={d.database_id} type="button" className="mi" role="menuitemradio" aria-checked={scope === d.database_id}
                      onClick={() => pickScope(d.database_id)}>
                      <Icon id="i-building" />
                      <span className="tx">{d.name}</span>
                      {scope === d.database_id && <Icon id="i-check" className="ck" />}
                    </button>
                  ))}
                  {me.data_scope.all_databases && dbs.length === 0 && (
                    <p className="a-xs" style={{ margin: "6px 10px 4px" }}>Perusahaan muncul di sini setelah database Accurate-nya diaktifkan.</p>
                  )}
                  {!me.data_scope.all_databases && dbs.length === 0 && (
                    <p className="a-xs" style={{ margin: "6px 10px 4px" }}>Belum ada database dalam cakupan Anda. Hubungi Super Admin.</p>
                  )}
                </div>
              )}
            </div>

            <div data-pop>
              <button type="button" className="a-user" aria-haspopup="menu" aria-expanded={menu === "user"}
                onClick={() => setMenu(menu === "user" ? null : "user")}>
                <span className="av" aria-hidden="true">{initials(me.name)}</span>
                <span className="who"><b>{me.name}</b><small>{role}</small></span>
                <Icon id="i-chev-d" size="sm" />
              </button>
              {menu === "user" && (
                <div className="a-menu pop" role="menu" style={{ right: 0, width: 280 }}>
                  <div style={{ padding: "8px 10px 6px" }}>
                    <b className="db t-lbl">{me.name}</b>
                    <span className="a-xs" style={{ wordBreak: "break-all" }}>{me.email}</span>
                  </div>
                  <hr />
                  <button type="button" className="mi" role="menuitem" onClick={logout} disabled={leaving}>
                    <Icon id="i-logout" />
                    <span className="tx">{leaving ? "Keluar…" : "Keluar"}</span>
                  </button>
                </div>
              )}
            </div>
          </header>
          <main className="a-content">{children}</main>
        </div>
      </div>

      <div className="narrow">
        <div className="a-card" style={{ maxWidth: 420, padding: 24 }}>
          <div className="a-empty p0">
            <Icon id="i-alert" />
            <h3>Layar terlalu sempit</h3>
            <p>Web admin dirancang untuk layar minimal 1024 piksel. Buka di komputer atau perbesar jendela browser.</p>
          </div>
        </div>
      </div>
    </CrumbContext.Provider>
    </DatabasesContext.Provider>
    </SetScopeContext.Provider>
    </ScopeContext.Provider>
  );
}
