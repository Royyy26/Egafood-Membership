"use client";

// Dialog keputusan A-03.3 (setujui), A-03.5 (tolak), A-03.6 (minta dokumen), pencabutan mapping, dan foto bukti
// yang diperbesar. Setiap dialog memakai satu Idempotency-Key (useSubmit) sehingga klik ganda tidak membuat dua
// keputusan atau dua pengajuan checker.
import { useEffect, useState } from "react";
import { Icon } from "@/components/Icon";
import { request } from "@/lib/client/api";
import { fdt, fdty, Frame, Hint, useSubmit } from "../../../accurate/common";
import { fpts } from "../../../transaksi/common";
import { MAP_BASE, type MappingDetail } from "../common";

type Common = { d: MappingDetail; onAuth: (e: unknown) => boolean; onClose: () => void; toText: (e: unknown) => string };
type Reason = { code: string; label: string; requires_note: boolean };

function ErrNote({ error }: { error: string | null }) {
  return error ? <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{error}</span></div> : null;
}

// Panjang teks bebas 5–500 karakter (backend tetap memeriksa).
function lenErr(s: string, touched: boolean, required: boolean): string | undefined {
  const n = s.trim().length;
  if (!touched) return undefined;
  if (n === 0) return required ? "REQUIRED" : undefined;
  return n < 5 ? "TOO_SHORT" : undefined;
}
const fieldCode = (c: string | undefined) => (c === "LENGTH" ? "TOO_SHORT" : c);

export function ApproveDialog({ d, who, shop, onAuth, onClose, toText, onDone }: Common & { who: string; shop: string; onDone: (queued: boolean) => void }) {
  const [note, setNote] = useState("");
  const { send, sending, error, fields } = useSubmit(`${MAP_BASE}/${d.id}/approve`, onAuth, "POST", toText);
  const imp = d.impact;
  const second = imp.requires_second_approval;
  async function submit() {
    const r = await send<{ status?: string; action_type?: string }>({ note: note.trim() || null });
    if (r.ok) onDone(!!r.data?.action_type);
  }
  return (
    <Frame title={`Hubungkan ${who} ke ${shop}?`} alert width={520} onClose={onClose}
      foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="button" className="a-btn pri" onClick={submit} disabled={sending}>
          {sending ? "Mengirim…" : second ? "Ajukan ke approver kedua" : "Setujui dan hubungkan"}
        </button>
      </>}>
      <ErrNote error={error} />
      <div className="a-note info"><Icon id="i-info" />
        <span><b>+{fpts(imp.claimable_points)} poin</b> dari {fpts(imp.claimable_delivery_orders)} faktur dalam masa klaim diklaim untuk {shop}.
          {imp.outside_claim_window_delivery_orders > 0 && <> {fpts(imp.outside_claim_window_delivery_orders)} faktur di luar masa klaim tidak ikut.</>}</span>
      </div>
      {second && (
        <div className="a-note warn"><Icon id="i-shield" />
          <span>Klaim di atas ambang. Pengajuan ini diteruskan ke <b>approver kedua</b>; mapping tetap menunggu sampai disetujui. Anda tidak bisa menyetujui pengajuan sendiri.</span>
        </div>
      )}
      <div className="a-field">
        <label htmlFor="ap-n">Catatan verifikasi</label>
        <div className={"a-in area" + (fields.note ? " err" : "")} style={{ minHeight: 64 }}>
          <textarea id="ap-n" value={note} maxLength={500} onChange={(e) => setNote(e.target.value)} />
        </div>
        <Hint code={fieldCode(fields.note)} text="Opsional · tercatat di riwayat dan audit log, tidak terlihat oleh member" />
      </div>
    </Frame>
  );
}

export function RejectDialog({ d, onAuth, onClose, toText, onDone }: Common & { onDone: () => void }) {
  const [reasons, setReasons] = useState<Reason[] | null>(null);
  const [code, setCode] = useState("");
  const [note, setNote] = useState("");
  const [touched, setTouched] = useState(false);
  const { send, sending, error, fields } = useSubmit(`${MAP_BASE}/${d.id}/reject`, onAuth, "POST", toText);
  useEffect(() => {
    request<{ data: Reason[] }>("GET", "/api/bff/reason-codes?context=MAPPING_REJECTION")
      .then((r) => setReasons(r.data))
      .catch((e) => { if (!onAuth(e)) setReasons([]); });
  }, [onAuth]);
  const reason = reasons?.find((r) => r.code === code);
  const codeErr = fields.reason_code ?? (touched && !code ? "REQUIRED" : undefined);
  const noteErr = fieldCode(fields.note) ?? lenErr(note, touched, !!reason?.requires_note);
  async function submit() {
    setTouched(true);
    const n = note.trim().length;
    if (!code || (reason?.requires_note && n < 5) || (n > 0 && n < 5)) return;
    const r = await send({ reason_code: code, note: note.trim() || null });
    if (r.ok) onDone();
  }
  return (
    <Frame title={`Tolak pengajuan ${d.member.name}?`} alert width={560} onClose={onClose}
      foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="button" className="a-btn dan" onClick={submit} disabled={sending || !reasons?.length}>{sending ? "Mengirim…" : "Tolak pengajuan"}</button>
      </>}>
      <ErrNote error={error} />
      <p>Faktur yang belum diklaim tetap belum diklaim dan bisa diklaim lewat pengajuan berikutnya selama masih dalam masa klaim. Menolak tidak menghapus poin apa pun.</p>
      <div className="a-field">
        <label id="rj-l">Alasan <span className="req">*</span></label>
        {!reasons ? <p className="a-sm">Memuat alasan…</p> : reasons.length === 0 ? (
          <div className="a-note warn"><Icon id="i-alert" /><span>Belum ada kode alasan penolakan mapping di Konfigurasi sistem.</span></div>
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
        <div className={"a-in area" + (noteErr ? " err" : "")} style={{ minHeight: 56 }}>
          <textarea id="rj-n" value={note} maxLength={500} onChange={(e) => setNote(e.target.value)} />
        </div>
        <Hint code={noteErr} text="Tercatat di riwayat dan audit log. Tidak dikirim ke member." />
      </div>
      {reason && (
        <div className="v-prev"><b>Yang dilihat member</b>{reason.label}</div>
      )}
    </Frame>
  );
}

export function RequestDocsDialog({ d, onAuth, onClose, toText, onDone }: Common & { onDone: () => void }) {
  const [msg, setMsg] = useState("");
  const [touched, setTouched] = useState(false);
  const { send, sending, error, fields } = useSubmit(`${MAP_BASE}/${d.id}/request-documents`, onAuth, "POST", toText);
  const msgErr = fieldCode(fields.message) ?? lenErr(msg, touched, true);
  async function submit() {
    setTouched(true);
    if (msg.trim().length < 5) return;
    const r = await send({ message: msg.trim() });
    if (r.ok) onDone();
  }
  return (
    <Frame title="Minta dokumen tambahan" width={520} onClose={onClose}
      foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="button" className="a-btn pri" onClick={submit} disabled={sending}>{sending ? "Mengirim…" : "Kirim permintaan"}</button>
      </>}>
      <ErrNote error={error} />
      <p>{d.member.name} bisa mengirim dokumen dari aplikasi. Pengajuan pindah ke tab &quot;Menunggu dokumen member&quot;. Bila tidak ada balasan sampai batas waktu di Konfigurasi sistem, pengajuan kembali ke antrean dengan penanda &quot;Tidak ada balasan&quot;.</p>
      <div className="a-field">
        <label htmlFor="rd-m">Pesan untuk member <span className="req">*</span></label>
        <div className={"a-in area" + (msgErr ? " err" : "")} style={{ minHeight: 72 }}>
          <textarea id="rd-m" value={msg} maxLength={500} onChange={(e) => setMsg(e.target.value)}
            placeholder="Sebutkan dokumen yang dibutuhkan, mis. foto faktur yang mencantumkan No. Pelanggan." />
        </div>
        <Hint code={msgErr} text="Dikirim ke member apa adanya. 5–500 karakter." />
      </div>
    </Frame>
  );
}

export function UnlinkDialog({ d, who, shop, onAuth, onClose, toText, onDone }: Common & { who: string; shop: string; onDone: () => void }) {
  const [reason, setReason] = useState("");
  const [touched, setTouched] = useState(false);
  const { send, sending, error, fields } = useSubmit(`${MAP_BASE}/${d.id}/unlink`, onAuth, "POST", toText);
  const rErr = fieldCode(fields.reason) ?? lenErr(reason, touched, true);
  async function submit() {
    setTouched(true);
    if (reason.trim().length < 5) return;
    const r = await send({ reason: reason.trim() });
    if (r.ok) onDone();
  }
  return (
    <Frame title={`Cabut mapping ${who} dari ${shop}?`} alert width={540} onClose={onClose}
      foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="button" className="a-btn dan" onClick={submit} disabled={sending}>{sending ? "Mengirim…" : "Ajukan pencabutan"}</button>
      </>}>
      <ErrNote error={error} />
      <div className="a-note warn"><Icon id="i-shield" />
        <span>Pencabutan diteruskan ke <b>approver kedua</b> dan berlaku sejak disetujui. Poin yang sudah tersedia tetap milik member; poin dari faktur yang belum tersedia dilepas dan bisa diklaim lagi lewat pengajuan baru.</span>
      </div>
      <div className="a-field">
        <label htmlFor="ul-r">Alasan <span className="req">*</span></label>
        <div className={"a-in area" + (rErr ? " err" : "")} style={{ minHeight: 64 }}>
          <textarea id="ul-r" value={reason} maxLength={500} onChange={(e) => setReason(e.target.value)} />
        </div>
        <Hint code={rErr} text="Tercatat di riwayat dan audit log. 5–500 karakter." />
      </div>
    </Frame>
  );
}

export function EvidenceDialog({ list, index, onIndex, onClose }: {
  list: MappingDetail["evidence"]; index: number; onIndex: (i: number) => void; onClose: () => void;
}) {
  const e = list[index];
  const [broken, setBroken] = useState(false);
  useEffect(() => setBroken(false), [index]);
  return (
    <Frame title={`Foto ${index + 1} dari ${list.length}`} width={880} onClose={onClose}
      foot={<>
        <span className="a-sm" style={{ marginRight: "auto" }}>Kiriman ke-{e.submission_round} · diunggah {fdty(e.uploaded_at)}</span>
        <button type="button" className="a-btn sec ico" aria-label="Foto sebelumnya" disabled={index <= 0} onClick={() => onIndex(index - 1)}><Icon id="i-chev-l" /></button>
        <button type="button" className="a-btn sec ico" aria-label="Foto berikutnya" disabled={index >= list.length - 1} onClick={() => onIndex(index + 1)}><Icon id="i-chev-r" /></button>
        <button type="button" className="a-btn gho" onClick={onClose}>Tutup</button>
      </>}>
      {broken ? (
        <div className="a-note err"><Icon id="i-alert" /><span>Foto tidak bisa dimuat. Tutup lalu coba lagi.</span></div>
      ) : (
        <img key={e.id} className="v-big" src={`/api/evidence/${e.id}`} alt={`Bukti ${index + 1} dari member, diunggah ${fdt(e.uploaded_at)}`}
          onError={() => setBroken(true)} />
      )}
    </Frame>
  );
}
