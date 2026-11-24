"use client";

// Dialog database Accurate dipakai A-02 dan A-27. Aktivasi, sinkron ulang rentang, dan penonaktifan diajukan ke
// maker-checker (dokumen 19 §3). Ubah jadwal langsung berlaku dengan alasan dan audit log (RAL-3).
import { useState } from "react";
import { Icon } from "@/components/Icon";
import { BASE, type Db, Frame, Hint, num, reasonErr, today, useSubmit } from "./common";

type DlgProps = { d: Db; onClose: () => void; onAuth: (e: unknown) => boolean; onDone: (text: string) => void };

export function ActivateDialog({ d, onClose, onAuth, onDone }: DlgProps) {
  const s = useSubmit(`${BASE}/databases/${d.id}/activate`, onAuth);
  const [interval, setIntervalMin] = useState("");
  const [from, setFrom] = useState("");
  const [note, setNote] = useState("");
  const [touched, setTouched] = useState(false);
  const n = Number(interval);
  const valid = Number.isInteger(n) && n >= 1 && !!from && from <= today();
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setTouched(true);
    if (!valid) return;
    if ((await s.send({ sync_interval_minutes: n, backfill_from_date: from, note: note.trim() || undefined })).ok) {
      onDone(`Aktivasi ${d.name} diajukan. Menunggu persetujuan Super Admin lain.`);
    }
  }
  const fe = (k: string) => s.fields[k] ?? (touched && k === "sync_interval_minutes" && !(Number.isInteger(n) && n >= 1) ? "REQUIRED"
    : touched && k === "backfill_from_date" && !from ? "REQUIRED" : undefined);
  return (
    <form onSubmit={submit}>
      <Frame title={`Aktifkan sinkron ${d.name}?`} onClose={onClose} foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="submit" className="a-btn pri" disabled={s.sending}>{s.sending ? "Mengajukan…" : "Ajukan aktivasi"}</button>
      </>}>
        <p>Database ID <span className="a-mono">{d.accurate_db_id}</span>. Setelah disetujui, sistem akan:</p>
        <ol className="b-dlg-list">
          <li>Membuka sesi database di Accurate.</li>
          <li>Menyinkronkan customer dan item.</li>
          <li>Menyinkronkan DO, faktur, dan retur sejak tanggal di bawah.</li>
        </ol>
        <div className="b-row2">
          <div className="a-field">
            <label htmlFor="f-int">Jadwal sinkron (menit) <span className="req">*</span></label>
            <div className={"a-in" + (fe("sync_interval_minutes") ? " err" : "")}>
              <input id="f-int" type="number" min={1} step={1} inputMode="numeric" value={interval} autoFocus
                onChange={(e) => setIntervalMin(e.target.value)} aria-invalid={!!fe("sync_interval_minutes")} />
            </div>
            <Hint code={fe("sync_interval_minutes")} text="Selang sinkron otomatis" />
          </div>
          <div className="a-field">
            <label htmlFor="f-from">Ambil dokumen sejak <span className="req">*</span></label>
            <div className={"a-in" + (fe("backfill_from_date") ? " err" : "")}>
              <input id="f-from" type="date" max={today()} value={from} onChange={(e) => setFrom(e.target.value)} aria-invalid={!!fe("backfill_from_date")} />
            </div>
            <Hint code={fe("backfill_from_date")} />
          </div>
        </div>
        <div className="a-field">
          <label htmlFor="f-note">Catatan untuk penyetuju</label>
          <div className="a-in area"><textarea id="f-note" maxLength={500} value={note} onChange={(e) => setNote(e.target.value)} /></div>
        </div>
        <div className="a-note warn"><Icon id="i-alert" /><span><b>Perhitungan poin tetap dijeda</b> sampai produk program untuk database ini dipilih. DO tetap disimpan dan dihitung setelahnya.</span></div>
        <div className="a-note info"><Icon id="i-shield" /><span>Diteruskan ke Super Admin lain untuk disetujui.</span></div>
        {s.error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{s.error}</span></div>}
      </Frame>
    </form>
  );
}

export function ResyncDialog({ d, onClose, onAuth, onDone }: DlgProps) {
  const s = useSubmit(`${BASE}/databases/${d.id}/resync-range`, onAuth);
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const [reason, setReason] = useState("");
  const [touched, setTouched] = useState(false);
  const r = reason.trim();
  const valid = !!from && !!to && from <= to && to <= today() && r.length >= 5;
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setTouched(true);
    if (!valid) return;
    if ((await s.send({ from, to, note: r })).ok) onDone(`Sinkron ulang ${d.name} diajukan. Menunggu persetujuan Super Admin lain.`);
  }
  const fe = (k: "from" | "to" | "note") => s.fields[k] ?? (!touched ? undefined
    : k === "from" && !from ? "REQUIRED"
    : k === "to" && !to ? "REQUIRED"
    : k === "to" && from && to < from ? "BEFORE_FROM"
    : k === "note" ? reasonErr(r, true) : undefined);
  return (
    <form onSubmit={submit}>
      <Frame title={`Sinkron ulang ${d.name}`} onClose={onClose} foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="submit" className="a-btn pri" disabled={s.sending}>{s.sending ? "Mengajukan…" : "Ajukan sinkron ulang"}</button>
      </>}>
        <p>Mengambil ulang DO dalam rentang tanggal dari Accurate, misalnya setelah ada koreksi massal di Accurate.</p>
        <div className="b-row2">
          <div className="a-field">
            <label htmlFor="f-a">Dari <span className="req">*</span></label>
            <div className={"a-in" + (fe("from") ? " err" : "")}><input id="f-a" type="date" max={today()} value={from} autoFocus onChange={(e) => setFrom(e.target.value)} /></div>
            <Hint code={fe("from")} />
          </div>
          <div className="a-field">
            <label htmlFor="f-b">Sampai <span className="req">*</span></label>
            <div className={"a-in" + (fe("to") ? " err" : "")}><input id="f-b" type="date" min={from || undefined} max={today()} value={to} onChange={(e) => setTo(e.target.value)} /></div>
            <Hint code={fe("to")} />
          </div>
        </div>
        <div className="a-field">
          <label htmlFor="f-r">Alasan <span className="req">*</span></label>
          <div className={"a-in area" + (fe("note") ? " err" : "")}><textarea id="f-r" maxLength={500} value={reason} onChange={(e) => setReason(e.target.value)} /></div>
          <Hint code={fe("note")} text="Tercatat di audit log" />
        </div>
        <div className="a-note info"><Icon id="i-info" /><span>Aman diulang: DO yang tidak berubah tidak menghasilkan entri. DO yang berubah dihitung ulang, dan poin member bisa bertambah atau berkurang.</span></div>
        <div className="a-note info"><Icon id="i-shield" /><span>Diteruskan ke Super Admin lain untuk disetujui.</span></div>
        {s.error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{s.error}</span></div>}
      </Frame>
    </form>
  );
}

export function DeactivateDialog({ d, onClose, onAuth, onDone }: DlgProps) {
  const s = useSubmit(`${BASE}/databases/${d.id}/deactivate`, onAuth);
  const [reason, setReason] = useState("");
  const [touched, setTouched] = useState(false);
  const r = reason.trim();
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setTouched(true);
    if (r.length < 5) return;
    if ((await s.send({ reason: r })).ok) onDone(`Penonaktifan ${d.name} diajukan. Menunggu persetujuan Super Admin lain.`);
  }
  const fe = s.fields.reason ?? reasonErr(r, touched);
  return (
    <form onSubmit={submit}>
      <Frame title={`Nonaktifkan ${d.name}?`} alert onClose={onClose} foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="submit" className="a-btn dan" disabled={s.sending}>{s.sending ? "Mengajukan…" : "Ajukan penonaktifan"}</button>
      </>}>
        <ul className="b-imp">
          <li><Icon id="i-refresh" /><span>Sinkron berhenti. DO baru tidak diproses sampai diaktifkan lagi.</span></li>
          <li><Icon id="i-hourglass" /><span>{d.pending_points > 0
            ? <><b>{num.format(d.pending_points)} poin tertunda</b> ditahan dan tidak bisa menjadi siap ditukar.</>
            : "Tidak ada poin tertunda dari database ini."}</span></li>
          <li><Icon id="i-wallet" /><span>Poin siap ditukar member tidak berubah.</span></li>
          <li><Icon id="i-server" /><span>Data yang sudah tersimpan tetap ada. Saat diaktifkan lagi, sinkron melanjutkan dari titik terakhir.</span></li>
        </ul>
        <div className="a-field">
          <label htmlFor="f-why">Alasan <span className="req">*</span></label>
          <div className={"a-in area" + (fe ? " err" : "")}><textarea id="f-why" maxLength={500} value={reason} autoFocus onChange={(e) => setReason(e.target.value)} /></div>
          <Hint code={fe} text="Tercatat di audit log" />
        </div>
        <div className="a-note info"><Icon id="i-shield" /><span>Diteruskan ke Super Admin lain untuk disetujui.</span></div>
        {s.error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{s.error}</span></div>}
      </Frame>
    </form>
  );
}

/** A-27.4: interval dalam menit. Batas minimum dari Konfigurasi sistem (sync.min_interval_minutes), diperiksa backend. */
export function ScheduleDialog({ d, current, onClose, onAuth, onDone }: DlgProps & { current: number | null }) {
  const s = useSubmit(`${BASE}/databases/${d.id}/schedule`, onAuth, "PATCH");
  const [interval, setIntervalMin] = useState(current ? String(current) : "");
  const [reason, setReason] = useState("");
  const [touched, setTouched] = useState(false);
  const n = Number(interval);
  const r = reason.trim();
  const okN = Number.isInteger(n) && n >= 1;
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setTouched(true);
    if (!okN || r.length < 5) return;
    if ((await s.send({ sync_interval_minutes: n, reason: r })).ok) onDone(`Jadwal ${d.name} diubah menjadi setiap ${n} menit.`);
  }
  const feN = s.fields.sync_interval_minutes ?? (touched && !okN ? "REQUIRED" : undefined);
  const feR = s.fields.reason ?? reasonErr(r, touched);
  return (
    <form onSubmit={submit}>
      <Frame title={`Ubah jadwal ${d.name}`} width={520} onClose={onClose} foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="submit" className="a-btn pri" disabled={s.sending}>{s.sending ? "Menyimpan…" : "Simpan jadwal"}</button>
      </>}>
        <div className="a-field">
          <label htmlFor="f-sch">Sinkron setiap <span className="req">*</span></label>
          <div className={"a-in" + (feN ? " err" : "")} style={{ width: 200 }}>
            <input id="f-sch" type="number" min={1} step={1} inputMode="numeric" value={interval} autoFocus
              onChange={(e) => setIntervalMin(e.target.value)} aria-invalid={!!feN} />
            <span className="a-sm" style={{ margin: 0 }}>menit</span>
          </div>
          <Hint code={feN} text={`${current ? `Saat ini setiap ${current} menit. ` : ""}Berlaku mulai run berikutnya.`} />
        </div>
        <div className="a-field">
          <label htmlFor="f-sr">Alasan <span className="req">*</span></label>
          <div className={"a-in area" + (feR ? " err" : "")}><textarea id="f-sr" maxLength={500} value={reason} onChange={(e) => setReason(e.target.value)} /></div>
          <Hint code={feR} text="Tercatat di audit log" />
        </div>
        <div className="a-note info"><Icon id="i-info" /><span>Jadwal lebih jarang membuat DO baru lebih lambat masuk dan poin tertunda lebih lambat muncul di aplikasi member. Tidak ada data yang terlewat.</span></div>
        {s.error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{s.error}</span></div>}
      </Frame>
    </form>
  );
}
