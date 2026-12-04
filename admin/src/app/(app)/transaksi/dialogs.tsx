"use client";

// Dialog bersama A-04 dan A-15: abaikan DO (RV-2) dan abaikan retur (A-15.3). Tanpa entri ledger → langsung dengan audit; sudah ada poin →
// pengajuan DO_REVIEW_IGNORE untuk approver kedua. Backend yang memutuskan; layar hanya memberi tahu sebelumnya.
import { useState } from "react";
import { Icon } from "@/components/Icon";
import { Frame, Hint, reasonErr, useSubmit } from "../accurate/common";
import { DO_BASE, fpts, RETURN_BASE, trxErr } from "./common";

export type IgnoreResult = { approval: boolean };

export function IgnoreDODialog({ id, number, company, frozen, onAuth, onClose, onDone }: {
  id: string; number: string; company: string; frozen: number | null;
  onAuth: (e: unknown) => boolean; onClose: () => void; onDone: (r: IgnoreResult) => void;
}) {
  const [reason, setReason] = useState("");
  const [touched, setTouched] = useState(false);
  const { send, sending, error, fields } = useSubmit(`${DO_BASE}/${id}/ignore`, onAuth, "POST", trxErr);
  const err = fields.reason ?? reasonErr(reason.trim(), touched);
  const withPoints = frozen != null && frozen !== 0;

  async function submit() {
    setTouched(true);
    if (reasonErr(reason.trim(), true)) return;
    const r = await send<{ action_type?: string }>({ reason: reason.trim() });
    if (r.ok) onDone({ approval: !!r.data?.action_type });
  }

  return (
    <Frame title={`Abaikan faktur ${number}?`} onClose={onClose}
      foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="button" className="a-btn pri" onClick={submit} disabled={sending}>
          {sending ? "Mengirim…" : withPoints ? "Ajukan abaikan" : "Abaikan faktur"}
        </button>
      </>}>
      <p>{company}</p>
      <ul className="b-imp">
        <li><Icon id="i-x" /><span>Faktur keluar dari antrean dan tidak dihitung lagi sampai dikembalikan. Tetap bisa dilihat dengan filter Status: Diabaikan.</span></li>
        {withPoints ? (
          <li><Icon id="i-shield" /><span>Ada <b>{fpts(frozen)} poin</b> dari faktur ini yang menjadi tetap, jadi perlu <b>persetujuan kedua</b>. Anda tidak bisa menyetujui pengajuan sendiri.</span></li>
        ) : (
          <li><Icon id="i-wallet" /><span>Belum ada poin dari faktur ini, jadi poin siapa pun tidak berubah.</span></li>
        )}
      </ul>
      {error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{error}</span></div>}
      <div className="a-field">
        <label htmlFor="ig-r">Alasan <span className="req">*</span></label>
        <div className={"a-in area" + (err ? " err" : "")}>
          <textarea id="ig-r" value={reason} maxLength={500} onChange={(e) => setReason(e.target.value)} onBlur={() => setTouched(true)} />
        </div>
        <Hint code={err} text="5–500 karakter · tercatat di audit log" />
      </div>
    </Frame>
  );
}

// A-15.3: abaikan retur yang belum terhubung ke DO. Poin siapa pun tidak berubah, jadi cukup alasan dan audit log
// tanpa persetujuan kedua (RV-4).
export function IgnoreReturnDialog({ id, number, summary, noCandidate, customer, onAuth, onClose, onDone }: {
  id: string; number: string; summary: string; noCandidate: boolean; customer: string | null;
  onAuth: (e: unknown) => boolean; onClose: () => void; onDone: () => void;
}) {
  const [reason, setReason] = useState("");
  const [touched, setTouched] = useState(false);
  const { send, sending, error, fields } = useSubmit(`${RETURN_BASE}/${id}/ignore`, onAuth, "POST", trxErr);
  const err = fields.reason ?? reasonErr(reason.trim(), touched);

  async function submit() {
    setTouched(true);
    if (reasonErr(reason.trim(), true)) return;
    const r = await send({ reason: reason.trim() });
    if (r.ok) onDone();
  }

  return (
    <Frame title={`Abaikan retur ${number}?`} onClose={onClose}
      foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="button" className="a-btn pri" onClick={submit} disabled={sending}>{sending ? "Mengirim…" : "Abaikan retur"}</button>
      </>}>
      <p>{summary}</p>
      <ul className="b-imp">
        {noCandidate && <li><Icon id="i-search" /><span>Tidak ada faktur {customer ?? "customer ini"} di perusahaan ini yang memuat barang retur dengan sisa qty.</span></li>}
        <li><Icon id="i-wallet" /><span>Poin tidak berubah. Retur keluar dari antrean dan tetap bisa dilihat dengan filter Status: Diabaikan.</span></li>
      </ul>
      {error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{error}</span></div>}
      <div className="a-field">
        <label htmlFor="igr-r">Alasan <span className="req">*</span></label>
        <div className={"a-in area" + (err ? " err" : "")}>
          <textarea id="igr-r" value={reason} maxLength={500} onChange={(e) => setReason(e.target.value)} onBlur={() => setTouched(true)} />
        </div>
        <Hint code={err} text="5–500 karakter · tercatat di audit log" />
      </div>
    </Frame>
  );
}
