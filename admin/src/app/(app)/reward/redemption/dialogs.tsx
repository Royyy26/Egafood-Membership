"use client";

// Dialog A-05.5 (tolak) dan A-05.8 (tandai dikirim). Satu Idempotency-Key per dialog (useSubmit); backend menolak
// perpindahan dari status yang sudah berubah, jadi klik ganda tidak mengembalikan poin dua kali.
import { useEffect, useState } from "react";
import { Icon } from "@/components/Icon";
import { request } from "@/lib/client/api";
import { Frame, Hint, useSubmit } from "../../accurate/common";
import { fpts } from "../../transaksi/common";
import { RDM_BASE, rdmErr, type RedemptionDetail } from "./common";

type Reason = { code: string; label: string; requires_note: boolean };
type Props = { d: RedemptionDetail; onAuth: (e: unknown) => boolean; onClose: () => void; onDone: (r: RedemptionDetail) => void };

function ErrNote({ error }: { error: string | null }) {
  return error ? <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{error}</span></div> : null;
}

const lenCode = (c: string | undefined) => (c === "LENGTH" ? "INVALID_LENGTH" : c);

export function RejectDialog({ d, onAuth, onClose, onDone }: Props) {
  const [reasons, setReasons] = useState<Reason[] | null>(null);
  const [code, setCode] = useState("");
  const [note, setNote] = useState("");
  const [restock, setRestock] = useState(true); // RX-4: bawaan menyala
  const [touched, setTouched] = useState(false);
  const { send, sending, error, fields } = useSubmit(`${RDM_BASE}/${d.id}/reject`, onAuth, "POST", rdmErr);
  useEffect(() => {
    request<{ data: Reason[] }>("GET", "/api/bff/reason-codes?context=REDEMPTION_REJECTION")
      .then((r) => setReasons(r.data))
      .catch((e) => { if (!onAuth(e)) setReasons([]); });
  }, [onAuth]);
  const reason = reasons?.find((r) => r.code === code);
  const n = note.trim().length;
  const codeErr = fields.reason_code ?? (touched && !code ? "REQUIRED" : undefined);
  const noteErr = fields.note ?? (touched && reason?.requires_note ? (n === 0 ? "REQUIRED" : n < 5 ? "TOO_SHORT" : undefined) : undefined);

  async function submit() {
    setTouched(true);
    if (!code || (reason?.requires_note && n < 5)) return;
    const r = await send<RedemptionDetail>({ reason_code: code, note: note.trim() || null, restock });
    if (r.ok) onDone(r.data);
  }
  return (
    <Frame title={`Tolak ${d.redemption_number}?`} alert width={520} onClose={onClose}
      foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="button" className="a-btn dan" onClick={submit} disabled={sending || !reasons?.length}>
          {sending ? "Menyimpan…" : "Tolak dan kembalikan poin"}
        </button>
      </>}>
      <ErrNote error={error} />
      <p>Poin <b style={{ color: "var(--text)" }}>{fpts(d.points_used)}</b> dikembalikan penuh ke {d.member.name}. Member melihat alasan ini di aplikasi.</p>
      <div className="a-field">
        <label id="rj-l">Alasan penolakan <span className="req">*</span></label>
        {!reasons ? <p className="a-sm">Memuat alasan…</p> : reasons.length === 0 ? (
          <div className="a-note warn"><Icon id="i-alert" /><span>Belum ada kode alasan penolakan redemption di Konfigurasi sistem.</span></div>
        ) : (
          <div className="v-rad" role="radiogroup" aria-labelledby="rj-l">
            {reasons.map((r) => (
              <label key={r.code} className={code === r.code ? "on" : ""}>
                <input type="radio" name="rj" value={r.code} checked={code === r.code} onChange={() => setCode(r.code)} />
                <span className="r" />{r.label}
              </label>
            ))}
          </div>
        )}
        <Hint code={codeErr} />
      </div>
      <div className="a-field">
        <label htmlFor="rj-n">Catatan internal {reason?.requires_note && <span className="req">*</span>}</label>
        <div className={"a-in area" + (noteErr ? " err" : "")} style={{ minHeight: 52 }}>
          <textarea id="rj-n" value={note} maxLength={500} onChange={(e) => setNote(e.target.value)} onBlur={() => setTouched(true)} />
        </div>
        <Hint code={noteErr} text="Tercatat di riwayat dan audit log. Tidak dikirim ke member." />
      </div>
      <label style={{ display: "flex", gap: 10, alignItems: "flex-start", cursor: "pointer" }}>
        <input type="checkbox" className="p-cbx" style={{ marginTop: 1, flex: "none" }} checked={restock} onChange={(e) => setRestock(e.target.checked)} />
        <span>
          <b style={{ display: "block", font: "600 13px/18px Inter" }}>Kembalikan 1 stok ke katalog</b>
          <span className="a-sm">
            {restock ? `Stok katalog menjadi ${fpts(d.reward_stock + 1)}.` : `Matikan jika barang memang tidak ada di gudang. Stok katalog tetap ${fpts(d.reward_stock)}.`}
          </span>
        </span>
      </label>
      {reason && <div className="v-prev"><b>Yang dilihat member</b>{reason.label}</div>}
    </Frame>
  );
}

export function ShipDialog({ d, onAuth, onClose, onDone }: Props) {
  const [courier, setCourier] = useState("");
  const [tracking, setTracking] = useState("");
  const [touched, setTouched] = useState(false);
  const { send, sending, error, fields } = useSubmit(`${RDM_BASE}/${d.id}/ship`, onAuth, "POST", rdmErr);
  const cErr = lenCode(fields.courier) ?? (touched && !courier.trim() ? "REQUIRED" : undefined);
  const tErr = lenCode(fields.tracking_number) ?? (touched && !tracking.trim() ? "REQUIRED" : undefined);
  async function submit() {
    setTouched(true);
    if (!courier.trim() || !tracking.trim()) return;
    const r = await send<RedemptionDetail>({ courier: courier.trim(), tracking_number: tracking.trim() });
    if (r.ok) onDone(r.data);
  }
  return (
    <Frame title={`Tandai ${d.redemption_number} dikirim`} width={520} onClose={onClose}
      foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="button" className="a-btn pri" onClick={submit} disabled={sending}>{sending ? "Menyimpan…" : "Simpan dan tandai dikirim"}</button>
      </>}>
      <ErrNote error={error} />
      <p>Member menerima notifikasi berisi kurir dan nomor resi. Tanggal kirim tercatat saat disimpan.</p>
      <div style={{ display: "grid", gridTemplateColumns: "180px 1fr", gap: 12 }}>
        <div className="a-field">
          <label htmlFor="sh-c">Kurir <span className="req">*</span></label>
          <div className={"a-in" + (cErr ? " err" : "")}>
            <input id="sh-c" value={courier} maxLength={100} autoComplete="off" onChange={(e) => setCourier(e.target.value)} />
          </div>
          <Hint code={cErr} />
        </div>
        <div className="a-field">
          <label htmlFor="sh-t">No. resi <span className="req">*</span></label>
          <div className={"a-in" + (tErr ? " err" : "")}>
            <input id="sh-t" className="a-mono" value={tracking} maxLength={100} autoComplete="off" onChange={(e) => setTracking(e.target.value)} />
          </div>
          <Hint code={tErr} text="Untuk voucher digital, isi kode atau cara pengirimannya." />
        </div>
      </div>
    </Frame>
  );
}
