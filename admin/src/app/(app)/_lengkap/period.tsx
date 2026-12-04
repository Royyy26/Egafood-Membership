"use client";

// Pemilih periode bersama (Laporan, Ledger poin; dokumen 49 AU-8): preset seperti Overview, rentang tanggal sendiri,
// dan bila diminta "Semua waktu".
import { useEffect, useState } from "react";
import { Icon } from "@/components/Icon";
import { today } from "../accurate/common";
import { dateOf, dm, monthLong, presetRange, PRESETS, type Preset } from "../_overview/OverviewScreen";

export type Period = Preset | "ALL";
const dmy = new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric" });
const fday = (s: string) => dmy.format(dateOf(s));

export function PeriodPicker({ preset, from, to, onPreset, onRange, allowAll }: {
  preset: Period; from: string; to: string; onPreset: (p: Period) => void; onRange: (r: [string, string]) => void;
  /** Tambah pilihan "Semua waktu" (tanpa filter tanggal), mis. Ledger poin. */
  allowAll?: boolean;
}) {
  const [open, setOpen] = useState<"" | "list" | "range">("");
  const [draft, setDraft] = useState<[string, string]>([from, to]);
  const t = today();
  useEffect(() => {
    if (!open) return;
    const close = (e: Event) => {
      if (e instanceof KeyboardEvent ? e.key === "Escape" : !(e.target as HTMLElement).closest("[data-rp-per]")) setOpen("");
    };
    document.addEventListener("keydown", close);
    document.addEventListener("mousedown", close);
    return () => { document.removeEventListener("keydown", close); document.removeEventListener("mousedown", close); };
  }, [open]);
  const label = preset === "ALL" ? "Semua waktu" : preset === "CUSTOM" ? "Rentang tanggal" : PRESETS.find(([p]) => p === preset)![1];
  return (
    <div className="o-pop" data-rp-per>
      <button type="button" className="o-per" aria-haspopup="menu" aria-expanded={!!open} onClick={() => setOpen(open ? "" : "list")}>
        <Icon id="i-calendar" />{label} {preset !== "ALL" && <small>{from === to ? fday(from) : `${dm.format(dateOf(from))} – ${fday(to)}`}</small>}<Icon id="i-chev-d" />
      </button>
      {open === "list" && (
        <div className="a-menu" role="menu" aria-label="Periode" style={{ left: 0, top: 42, width: 260 }}>
          {allowAll && (
            <button type="button" className="mi" role="menuitemradio" aria-checked={preset === "ALL"} onClick={() => { onPreset("ALL"); setOpen(""); }}>
              {preset === "ALL" ? <Icon id="i-check" className="ck" /> : <span style={{ width: 16 }} />}<span className="tx">Semua waktu</span>
            </button>
          )}
          {PRESETS.map(([p, l]) => (
            <button key={p} type="button" className="mi" role="menuitemradio" aria-checked={preset === p} onClick={() => { onPreset(p); setOpen(""); }}>
              {preset === p ? <Icon id="i-check" className="ck" /> : <span style={{ width: 16 }} />}
              <span className="tx">{l}{p === "PREV" && <small>{monthLong.format(dateOf(presetRange(p, t)[0]))}</small>}</span>
            </button>
          ))}
          <hr />
          <button type="button" className="mi" role="menuitem" onClick={() => { setDraft(preset === "ALL" ? ["", ""] : [from, to]); setOpen("range"); }}>
            <Icon id="i-calendar" /><span className="tx">Rentang tanggal…<small>Paling panjang 366 hari</small></span>
          </button>
        </div>
      )}
      {open === "range" && (
        <form className="a-menu o-range" aria-label="Rentang tanggal" style={{ left: 0, top: 42, width: 280 }}
          onSubmit={(e) => { e.preventDefault(); onRange(draft); setOpen(""); }}>
          <div className="a-field"><label htmlFor="rp-from">Dari</label>
            <div className="a-in"><input id="rp-from" type="date" required max={draft[1] || t} value={draft[0]} autoFocus onChange={(e) => setDraft([e.target.value, draft[1]])} /></div></div>
          <div className="a-field"><label htmlFor="rp-to">Sampai</label>
            <div className="a-in"><input id="rp-to" type="date" required min={draft[0] || undefined} max={t} value={draft[1]} onChange={(e) => setDraft([draft[0], e.target.value])} /></div></div>
          <div className="o-range-act">
            <button type="button" className="a-btn gho" onClick={() => setOpen("list")}>Batal</button>
            <button type="submit" className="a-btn pri" disabled={!draft[0] || !draft[1] || draft[0] > draft[1]}>Terapkan</button>
          </div>
        </form>
      )}
    </div>
  );
}
