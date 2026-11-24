"use client";

// A-26 Koneksi akun Accurate. Satu akun integrasi untuk semua database (RAL-1). Token tidak pernah ditampilkan;
// yang tampil hanya masa berlakunya. Pemutusan lewat maker-checker (RAL-2).
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { Icon } from "@/components/Icon";
import { request } from "@/lib/client/api";
import {
  type Account, BASE, Card, EmptyCard, errText, fdty, fsince, Frame, Hint, reasonErr, useAuthFail, useSubmit, useToast,
} from "../common";

export type KoneksiCan = { configure: boolean; databases: boolean; audit: boolean };

type AuditEntry = { id: string; occurred_at: string; actor: { name: string } | null; action: string };

// Arti scope dalam bahasa admin (dokumen 23 §3 butir 2). Scope yang tidak dikenal tetap tampil dengan kodenya.
const SCOPE_TEXT: Record<string, string> = {
  customer_view: "Membaca data customer",
  delivery_order_view: "Membaca delivery order",
  sales_invoice_view: "Membaca faktur penjualan",
  sales_return_view: "Membaca retur penjualan",
  item_view: "Membaca daftar barang",
};

const HISTORY: Record<string, [string, string?]> = {
  "accurate_account.connect": ["Akun dihubungkan"],
  "accurate_account.reconnect": ["Akun dihubungkan ulang"],
  "accurate_account.token_refresh": ["Token diperbarui otomatis"],
  "accurate_account.error": ["Token ditolak Accurate", "err"],
  "accurate_account.disconnect": ["Akun diputus", "err"],
  "accurate_account.connect_rejected": ["Login dengan akun lain ditolak", "warn"],
  "accurate_database.discover": ["Daftar database dimuat ulang"],
};

/** Kata konfirmasi bila Accurate tidak mengembalikan email akun (sama dengan backend). */
const CONFIRM_WORD = "PUTUSKAN";

// Hasil callback OAuth (?akun=...). "akun-berbeda" tampil sebagai catatan tetap (A-26.4), bukan toast.
const AKUN: Record<string, { text: string; err?: boolean }> = {
  terhubung: { text: "Akun Accurate terhubung. Daftar database sedang diambil dari Accurate." },
  gagal: { text: "Akun Accurate gagal dihubungkan. Coba lagi.", err: true },
  kedaluwarsa: { text: "Waktu menghubungkan akun habis. Ulangi dari tombol Hubungkan.", err: true },
  ditolak: { text: "Akses ke Accurate tidak diberikan, jadi akun belum terhubung.", err: true },
};

export function KoneksiScreen({ can }: { can: KoneksiCan }) {
  const router = useRouter();
  const fail = useAuthFail();
  const [toastEl, setToast] = useToast();
  const [accounts, setAccounts] = useState<Account[] | null>(null);
  const [history, setHistory] = useState<AuditEntry[] | null>(null);
  const [loadErr, setLoadErr] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [mismatch, setMismatch] = useState(false);
  const [poll, setPoll] = useState(0);
  const [dialog, setDialog] = useState(false);

  const load = useCallback(async () => {
    try {
      const r = await request<{ data: Account[] }>("GET", `${BASE}/status`);
      setAccounts(r.data);
      setLoadErr(null);
      if (can.audit) {
        request<{ data: AuditEntry[] }>("GET", "/api/bff/audit-logs?entity_type=accurate_account&limit=6")
          .then((h) => setHistory(h.data))
          .catch((e) => { if (!fail(e)) setHistory([]); });
      }
      return r.data;
    } catch (e) {
      if (!fail(e)) setLoadErr(errText(e));
      return null;
    }
  }, [can.audit, fail]);

  useEffect(() => {
    void load();
    const akun = new URLSearchParams(window.location.search).get("akun");
    if (akun) {
      if (akun === "akun-berbeda") setMismatch(true);
      else if (AKUN[akun]) setToast(AKUN[akun]);
      if (akun === "terhubung") setPoll(10);
      router.replace("/accurate/koneksi");
    }
  }, [load, router, setToast]);

  // Discovery berjalan di worker: muat ulang beberapa kali sampai database pertama muncul.
  useEffect(() => {
    if (poll <= 0) return;
    const t = setTimeout(async () => {
      const a = await load();
      const cur = a?.find((x) => x.connection_status !== "DISCONNECTED");
      setPoll(cur && cur.database_count.total > 0 ? 0 : poll - 1);
    }, 3000);
    return () => clearTimeout(t);
  }, [poll, load]);

  async function connect() {
    setBusy(true);
    try {
      const r = await request<{ data: { authorize_url: string } }>("POST", `${BASE}/connect`);
      // Login dan izin dilakukan admin sendiri di halaman Accurate; aplikasi tidak pernah melihat kata sandinya.
      window.location.assign(r.data.authorize_url);
    } catch (e) {
      if (!fail(e)) setToast({ text: errText(e), err: true });
      setBusy(false);
    }
  }

  const header = (
    <div className="a-pagehd" style={{ marginBottom: 14 }}>
      <div className="t">
        <h1 className="a-h1">Koneksi akun Accurate</h1>
        <p className="a-sm">Satu akun Accurate untuk semua database. Login dilakukan di halaman Accurate; sistem ini tidak menerima atau menyimpan kata sandi Accurate.</p>
      </div>
    </div>
  );

  if (loadErr && !accounts) {
    return (
      <>
        {header}
        <EmptyCard icon="i-wifi-off" title="Status koneksi tidak bisa dimuat" text={loadErr}>
          <div className="a-acts"><button type="button" className="a-btn sec" onClick={() => void load()}><Icon id="i-refresh" />Coba lagi</button></div>
        </EmptyCard>
      </>
    );
  }
  if (!accounts) {
    return <>{header}<EmptyCard icon="i-hourglass" title="Memuat status koneksi…" /></>;
  }

  // Akun yang dipakai: yang belum diputus; bila semua sudah diputus, yang terakhir.
  const acc = accounts.find((a) => a.connection_status !== "DISCONNECTED") ?? accounts[accounts.length - 1];

  if (!acc) {
    return (
      <>
        {header}
        <EmptyCard title="Belum ada akun Accurate yang terhubung" height={420}
          text="Hubungkan akun khusus integrasi. Daftar database diambil otomatis dari akun tersebut, jadi nama dan jumlah perusahaan tidak perlu diisi di sini.">
          {can.configure ? (
            <div className="a-acts">
              <button type="button" className="a-btn pri" onClick={connect} disabled={busy}>
                <Icon id="i-link" />{busy ? "Membuka Accurate…" : "Hubungkan akun Accurate"}
              </button>
            </div>
          ) : <p className="a-xs">Akun Accurate dihubungkan oleh Super Admin.</p>}
        </EmptyCard>
        {toastEl}
      </>
    );
  }

  const ok = acc.connection_status === "CONNECTED";
  const off = acc.connection_status === "DISCONNECTED";
  const broken = !ok && !off;
  const who = acc.user_email ?? "Akun integrasi";
  const dc = acc.database_count;

  return (
    <>
      {header}

      {mismatch && (
        <div className="a-note warn" style={{ marginBottom: 14, alignItems: "center" }} role="alert">
          <Icon id="i-alert" />
          <span style={{ flex: 1 }}>
            <b>Anda login dengan akun Accurate lain, bukan akun integrasi{acc.user_email ? ` ${acc.user_email}` : ""}.</b>{" "}
            Koneksi tidak diubah. Login ulang dengan akun integrasi, atau putuskan akun ini dulu bila memang ingin mengganti akun.
          </span>
          {can.configure && (
            <button type="button" className="a-btn sec sm" style={{ marginLeft: 12 }} onClick={connect} disabled={busy}><Icon id="i-link" />Coba lagi</button>
          )}
          <button type="button" className="a-btn gho ico sm" aria-label="Tutup catatan" onClick={() => setMismatch(false)}><Icon id="i-x" /></button>
        </div>
      )}

      {broken && (
        <div className="a-note err" style={{ marginBottom: 14 }}>
          <Icon id="i-wifi-off" />
          <span>
            <b>
              {acc.connection_status === "SCOPE_ERROR" ? "Izin akses akun Accurate tidak lengkap" : "Accurate menolak token, dan pembaruan otomatis juga gagal"}
              {acc.last_error_at ? ` sejak ${fsince(acc.last_error_at)}` : ""}.
            </b>{" "}
            Semua database berhenti sinkron sampai akun dihubungkan ulang. Data yang sudah masuk aman; saat terhubung lagi, sinkron melanjutkan dari titik terakhir.
          </span>
        </div>
      )}

      {acc.pending_approval && (
        <div className="a-note info" style={{ marginBottom: 14 }}>
          <Icon id="i-shield" />
          <span>Pemutusan akun diajukan {acc.pending_approval.maker.name}, {fdty(acc.pending_approval.created_at)}. Menunggu persetujuan Super Admin lain; koneksi tetap berjalan sampai disetujui.</span>
        </div>
      )}

      <div className="c-grid">
        <div className="c-col">
          <Card title="Status koneksi">
            <div className="c-acct">
              <span className={"ico " + (ok ? "ok" : off ? "neu" : "err")}><Icon id={ok ? "i-link" : "i-wifi-off"} /></span>
              <span className="t">{ok ? "Terhubung" : off ? "Diputus" : "Terputus"}<small>{who}</small></span>
              {ok && <span className="a-st ok"><Icon id="i-check" />Normal</span>}
              {broken && <span className="a-st err"><Icon id="i-x" />{acc.connection_status === "SCOPE_ERROR" ? "Izin tidak lengkap" : "Token ditolak"}</span>}
              {off && <span className="a-st neu"><Icon id="i-info" />Tidak dipakai</span>}
            </div>
            <dl className="a-kv" style={{ marginTop: 14 }}>
              <dt>Metode</dt><dd>{acc.auth_type === "OAUTH" ? "OAuth Accurate Online" : "API Token Accurate"}</dd>
              {acc.last_connected_at && (
                <><dt>Terhubung sejak</dt><dd>{fdty(acc.last_connected_at)}{acc.connected_by && ` · oleh ${acc.connected_by.name}`}</dd></>
              )}
              {ok && acc.token_expires_at && (
                <><dt>Token berlaku sampai</dt><dd>{fdty(acc.token_expires_at)} · diperbarui otomatis sebelum habis</dd></>
              )}
              {broken && acc.last_error_at && (
                <><dt>Gagal sejak</dt><dd>{fdty(acc.last_error_at)}{acc.last_error_code && <> · <span className="a-mono">{acc.last_error_code}</span></>}</dd></>
              )}
              <dt>Database</dt>
              <dd>
                {dc.total} database
                {ok && ` · ${dc.active} aktif${dc.new ? `, ${dc.new} baru ditemukan` : ""}`}
                {broken && dc.active > 0 && " · semua berhenti sinkron"}
                {can.databases && <> · <Link href="/accurate/database" style={{ color: "var(--link)", fontWeight: 600 }}>Lihat database</Link></>}
                {poll > 0 && <span className="b-run" style={{ marginLeft: 8 }}><span className="sp" aria-hidden="true" />Mengambil daftar</span>}
              </dd>
            </dl>
            {can.configure && (
              <div className="c-acts">
                <button type="button" className={"a-btn " + (ok ? "sec" : "pri")} onClick={connect} disabled={busy}>
                  <Icon id="i-link" />{busy ? "Membuka Accurate…" : ok ? "Hubungkan ulang" : off ? "Hubungkan akun" : "Hubungkan ulang akun"}
                </button>
                <span className="a-sp" />
                {!off && (
                  <button type="button" className="a-btn dan-o" disabled={!!acc.pending_approval} onClick={() => setDialog(true)}>Putuskan…</button>
                )}
              </div>
            )}
          </Card>

          <Card title="Izin yang diberikan" extra={<span className="a-xs">Dari Accurate saat login</span>}>
            {acc.scopes.length > 0 ? (
              <ul className="c-scl">
                {acc.scopes.map((s) => <li key={s}><span className="a-mono">{s}</span>{SCOPE_TEXT[s] && <span>{SCOPE_TEXT[s]}</span>}</li>)}
              </ul>
            ) : <p className="a-sm" style={{ margin: 0 }}>Accurate tidak mengirim daftar izin untuk akun ini.</p>}
            <div className="a-note info" style={{ marginTop: 12 }}>
              <Icon id="i-shield" />
              <span>Semua izin hanya membaca. Sistem ini tidak menulis atau mengubah apa pun di Accurate.</span>
            </div>
          </Card>
        </div>

        <div className="c-col">
          <Card title="Disarankan">
            <p className="c-tip">Pakai <b>akun khusus integrasi</b>, bukan akun pribadi staf. Koneksi tetap jalan saat staf pindah tugas atau keluar.</p>
            <p className="c-tip">Akun itu perlu akses ke semua database yang akan diproses. Database yang tidak bisa diakses akun ini tidak muncul di daftar.</p>
            <p className="c-tip">Satu akun integrasi untuk seluruh sistem. Untuk mengganti akun, putuskan dulu, lalu hubungkan akun baru.</p>
          </Card>
          {can.audit && (
            <Card title="Riwayat koneksi" extra={<Link href="/sistem/audit-log" className="a-xs" style={{ color: "var(--link)", fontWeight: 600 }}>Audit log</Link>}>
              {history === null ? <p className="a-sm" style={{ margin: 0 }}>Memuat riwayat…</p>
                : history.length === 0 ? <p className="a-sm" style={{ margin: 0 }}>Belum ada riwayat.</p>
                : (
                  <ul className="a-tl">
                    {history.map((h) => {
                      const [t, c] = HISTORY[h.action] ?? [h.action];
                      return <li key={h.id} className={c}>{t}<small>{fdty(h.occurred_at)} · {h.actor?.name ?? "sistem"}</small></li>;
                    })}
                  </ul>
                )}
            </Card>
          )}
        </div>
      </div>

      {dialog && (
        <DisconnectDialog acc={acc} onClose={() => setDialog(false)} onAuth={fail}
          onDone={(text) => { setDialog(false); setToast({ text }); void load(); }} />
      )}
      {toastEl}
    </>
  );
}

function DisconnectDialog({ acc, onClose, onAuth, onDone }: {
  acc: Account; onClose: () => void; onAuth: (e: unknown) => boolean; onDone: (text: string) => void;
}) {
  const s = useSubmit(`${BASE}/disconnect`, onAuth);
  const target = acc.user_email?.trim() || CONFIRM_WORD;
  const [confirm, setConfirm] = useState("");
  const [reason, setReason] = useState("");
  const [touched, setTouched] = useState(false);
  const r = reason.trim();
  const match = confirm.trim().toLowerCase() === target.toLowerCase();
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setTouched(true);
    if (!match || r.length < 5) return;
    if ((await s.send({ account_id: acc.id, confirm: confirm.trim(), reason: r })).ok) {
      onDone("Pemutusan akun diajukan. Menunggu persetujuan Super Admin lain.");
    }
  }
  const feC = s.fields.confirm ?? (touched && !confirm.trim() ? "REQUIRED" : touched && !match ? "MISMATCH" : undefined);
  const feR = s.fields.reason ?? reasonErr(r, touched);
  const active = acc.database_count.active;
  return (
    <form onSubmit={submit}>
      <Frame title="Putuskan akun Accurate?" alert width={580} onClose={onClose} foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="submit" className="a-btn dan" disabled={s.sending || !match}>{s.sending ? "Mengajukan…" : "Ajukan pemutusan"}</button>
      </>}>
        <ul className="b-imp">
          <li><Icon id="i-refresh" /><span>{active > 0
            ? <><b>{active} database aktif berhenti sinkron.</b> DO baru tidak masuk sampai akun dihubungkan lagi.</>
            : "Tidak ada database aktif yang terdampak."}</span></li>
          <li><Icon id="i-lock" /><span>Token dihapus dari sistem ini. Izin aplikasi di sisi Accurate dicabut sendiri oleh pemilik akun di Accurate.</span></li>
          <li><Icon id="i-wallet" /><span>Poin member dan data yang sudah tersimpan tidak berubah.</span></li>
          <li><Icon id="i-server" /><span>Status aktif database tetap. Saat akun dihubungkan lagi, sinkron melanjutkan dari titik terakhir.</span></li>
        </ul>
        <div className="a-field">
          <label htmlFor="f-cf">{acc.user_email ? "Ketik email akun untuk konfirmasi" : `Ketik ${CONFIRM_WORD} untuk konfirmasi`} <span className="req">*</span></label>
          <div className={"a-in" + (feC ? " err" : "")}>
            <input id="f-cf" type="text" autoComplete="off" spellCheck={false} value={confirm} autoFocus
              onChange={(e) => setConfirm(e.target.value)} aria-invalid={!!feC} />
            {match && <Icon id="i-check" />}
          </div>
          <Hint code={feC} text={`Ketik: ${target}`} />
        </div>
        <div className="a-field">
          <label htmlFor="f-dr">Alasan <span className="req">*</span></label>
          <div className={"a-in area" + (feR ? " err" : "")}><textarea id="f-dr" maxLength={500} value={reason} onChange={(e) => setReason(e.target.value)} /></div>
          <Hint code={feR} text="Tercatat di audit log" />
        </div>
        <div className="a-note info"><Icon id="i-shield" /><span>Diteruskan ke Super Admin lain untuk disetujui. Koneksi tetap berjalan sampai disetujui.</span></div>
        {s.error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span>{s.error}</span></div>}
      </Frame>
    </form>
  );
}
