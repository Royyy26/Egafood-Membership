"use client";

// Kategori member ditetapkan admin (V3-4, dokumen 49 P-2/DP-2): POST /admin/members/{id}/category dengan alasan,
// tercatat di audit log. Dipakai Member terhubung dan Detail member.
import { useState } from "react";
import { Icon } from "@/components/Icon";
import { Frame, Hint, type Option, useSubmit } from "../accurate/common";

export const CAT: Option<string>[] = [["", "Semua"], ["DISTRIBUTOR", "Distributor"], ["AGENT", "Agen"], ["CUSTOMER", "Pelanggan"]];
// Sumber kategori selain ADMIN: DEFAULT = bawaan saat daftar (belum ditetapkan admin), SELF_DECLARED = diisi member (data lama).
export const SOURCE: Record<string, string> = { DEFAULT: "Belum ditetapkan admin", SELF_DECLARED: "Diisi member" };

// Alasan 3–500 karakter (backend tetap memeriksa).
export function CategoryDialog({ row, onAuth, onClose, onDone }: {
  row: { id: string; name: string; category: string }; onAuth: (e: unknown) => boolean; onClose: () => void; onDone: (category: string) => void;
}) {
  const [cat, setCat] = useState(row.category);
  const [reason, setReason] = useState("");
  const [touched, setTouched] = useState(false);
  const { send, sending, error, fields } = useSubmit(`/api/bff/members/${row.id}/category`, onAuth);
  const n = reason.trim().length;
  const local = !touched ? undefined : n === 0 ? "REQUIRED" : n < 3 ? "MIN_3" : undefined;
  const reasonErr = fields.reason === "LENGTH" ? (n > 500 ? "TOO_LONG" : "MIN_3") : fields.reason ?? local;
  async function submit() {
    setTouched(true);
    if (n < 3 || n > 500) return;
    const r = await send<{ category: string }>({ category: cat, reason: reason.trim() });
    if (r.ok) onDone(r.data?.category ?? cat);
  }
  return (
    <Frame title={`Ubah kategori ${row.name}`} width={500} onClose={onClose}
      foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="button" className="a-btn pri" onClick={submit} disabled={sending}>{sending ? "Menyimpan…" : "Simpan kategori"}</button>
      </>}>
      {error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{error}</span></div>}
      <div className="a-field">
        <label id="kc-l">Kategori <span className="req">*</span></label>
        <div className="v-rad" role="radiogroup" aria-labelledby="kc-l">
          {CAT.slice(1).map(([v, l]) => (
            <label key={v} className={cat === v ? "on" : ""}>
              <input type="radio" name="kc" value={v} checked={cat === v} onChange={() => setCat(v)} />
              <span className="r" />{l}
            </label>
          ))}
        </div>
        <Hint code={fields.category} />
      </div>
      <div className="a-field">
        <label htmlFor="kc-r">Alasan <span className="req">*</span></label>
        <div className={"a-in area" + (reasonErr ? " err" : "")} style={{ minHeight: 64 }}>
          <textarea id="kc-r" value={reason} maxLength={500} onChange={(e) => setReason(e.target.value)} onBlur={() => setTouched(true)} />
        </div>
        <Hint code={reasonErr} text="Tercatat di audit log bersama kategori sebelumnya." />
      </div>
      <div className="a-note info"><Icon id="i-info" />
        <span>Kategori baru berlaku untuk faktur yang dihitung setelah ini. Poin dari faktur yang sudah dihitung tidak berubah.</span>
      </div>
    </Frame>
  );
}
