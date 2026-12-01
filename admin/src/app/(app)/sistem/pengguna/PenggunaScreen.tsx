"use client";

// A-30 Pengguna & role. Pengguna: GET/POST/PATCH /admin/users, buat ulang undangan. Role: GET/POST/PUT /admin/roles,
// katalog izin GET /admin/permissions. Anti-eskalasi ditegakkan backend: admin tidak bisa memberi izin atau cakupan
// data yang tidak ia miliki, dan tidak bisa mengubah status, role, atau cakupan dirinya sendiri.
import { useCallback, useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { useScopeDatabases } from "@/components/Shell";
import { isApiError, request } from "@/lib/client/api";
import { type AdminRef, type CompanyRef, Drawer, errText, fdt, Frame, num, useAuthFail, useSubmit, useToast } from "../../accurate/common";

type Status = "ACTIVE" | "SUSPENDED" | "DEACTIVATED";
type User = {
  id: string; email: string; name: string; status: Status; roles: AdminRef[];
  data_scope: { all_databases: boolean; databases: CompanyRef[] };
  totp_enabled: boolean; invitation_pending: boolean; last_login_at: string | null;
};
type Invitation = { url: string; expires_at: string };
type Role = { id: string; code: string; name: string; description: string | null; permissions: string[] };
type Perm = { code: string; description: string };
type Toast = { text: string; err?: boolean };

const PAGE_SIZE = 25;
const STATUS: Record<Status, [string, string]> = { ACTIVE: ["ok", "Aktif"], SUSPENDED: ["wait", "Ditangguhkan"], DEACTIVATED: ["neu", "Nonaktif"] };
const FIELD: Record<string, string> = {
  REQUIRED: "Wajib diisi.", LENGTH: "Panjang tidak sesuai.", INVALID: "Format tidak valid.", TAKEN: "Email sudah dipakai admin lain.",
  NOT_FOUND: "Ada pilihan yang tidak ditemukan.", TOO_LONG: "Terlalu panjang.", MUST_BE_EMPTY: "Kosongkan pilihan perusahaan.",
};

function userErr(e: unknown): string {
  if (isApiError(e) && e.code === "FORBIDDEN") return "Ditolak: Anda tidak bisa memberi izin atau cakupan data yang tidak Anda miliki, atau mengelola admin di luar cakupan Anda.";
  if (isApiError(e) && e.code === "CONFLICT") return "Kode role sudah dipakai. Pilih kode lain.";
  return errText(e);
}
const fieldText = (c?: string) => (c ? (c.startsWith("UNKNOWN:") ? "Izin tidak dikenal." : FIELD[c] ?? "Tidak valid.") : undefined);
const Err = ({ c }: { c?: string }) => (c ? <span className="hint err"><Icon id="i-alert" />{fieldText(c)}</span> : null);

function UserStatus({ u }: { u: User }) {
  if (u.status === "ACTIVE" && u.invitation_pending) return <span className="a-st wait"><Icon id="i-hourglass" />Undangan belum diterima</span>;
  const [cls, label] = STATUS[u.status];
  return <span className={"a-st " + cls}>{label}</span>;
}
const scopeText = (u: User) => (u.data_scope.all_databases ? "Semua perusahaan" : u.data_scope.databases.length === 0 ? "Tanpa perusahaan"
  : u.data_scope.databases.map((d) => d.name).join(", "));

// ---------- pilihan role dan cakupan ----------

function RolePick({ roles, value, onChange, err }: { roles: Role[]; value: string[]; onChange: (v: string[]) => void; err?: string }) {
  return (
    <fieldset className="pu-set">
      <legend>Role <span className="req">*</span></legend>
      <div className="pu-checks">
        {roles.map((r) => (
          <label key={r.id} className="pu-check">
            <input type="checkbox" checked={value.includes(r.id)} onChange={(e) => onChange(e.target.checked ? [...value, r.id] : value.filter((x) => x !== r.id))} />
            <span><b>{r.name}</b><small>{num.format(r.permissions.length)} izin</small></span>
          </label>
        ))}
      </div>
      <Err c={err} />
    </fieldset>
  );
}

function ScopePick({ canAll, all, ids, onChange, err }: {
  canAll: boolean; all: boolean; ids: string[]; onChange: (all: boolean, ids: string[]) => void; err?: string;
}) {
  const dbs = useScopeDatabases();
  return (
    <fieldset className="pu-set">
      <legend>Cakupan data <span className="req">*</span></legend>
      <div className="pu-radios">
        {canAll && <label><input type="radio" name="pu-scope" checked={all} onChange={() => onChange(true, [])} />Semua perusahaan, termasuk yang ditambahkan nanti</label>}
        <label><input type="radio" name="pu-scope" checked={!all} onChange={() => onChange(false, ids)} />Perusahaan tertentu</label>
      </div>
      {!all && (
        <div className="pu-checks pu-dbs">
          {dbs.length === 0 ? <p className="a-xs">Belum ada perusahaan aktif yang bisa dipilih.</p> : dbs.map((d) => (
            <label key={d.database_id} className="pu-check">
              <input type="checkbox" checked={ids.includes(d.database_id)}
                onChange={(e) => onChange(false, e.target.checked ? [...ids, d.database_id] : ids.filter((x) => x !== d.database_id))} />
              <span><b>{d.name}</b></span>
            </label>
          ))}
        </div>
      )}
      {!all && ids.length === 0 && <span className="hint">Tanpa perusahaan, admin hanya melihat data yang tidak terikat perusahaan (mis. reward).</span>}
      <Err c={err} />
    </fieldset>
  );
}

// ---------- dialog pengguna ----------

function UserDialog({ user, roles, canAll, onClose, onSaved }: {
  user: User | null; roles: Role[]; canAll: boolean; onClose: () => void; onSaved: (u: User, inv?: Invitation) => void;
}) {
  const fail = useAuthFail();
  const { send, sending, error, fields } = useSubmit(user ? `/api/bff/users/${user.id}` : "/api/bff/users", fail, user ? "PATCH" : "POST", userErr);
  const [name, setName] = useState(user?.name ?? "");
  const [email, setEmail] = useState("");
  const [roleIds, setRoleIds] = useState<string[]>(user?.roles.map((r) => r.id) ?? []);
  const [all, setAll] = useState(user ? user.data_scope.all_databases : false);
  const [dbIds, setDbIds] = useState<string[]>(user?.data_scope.databases.map((d) => d.database_id) ?? []);
  const [local, setLocal] = useState<Record<string, string>>({});
  const f = { ...fields, ...local };

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    const l: Record<string, string> = {};
    if (name.trim().length < 2) l.name = "LENGTH";
    if (!user && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim())) l.email = "INVALID";
    if (roleIds.length === 0) l.role_ids = "REQUIRED";
    setLocal(l);
    if (Object.keys(l).length) return;
    const scope = { all_databases: all, database_ids: all ? [] : dbIds };
    const body = user ? { name: name.trim(), role_ids: roleIds, data_scope: scope }
      : { email: email.trim(), name: name.trim(), role_ids: roleIds, data_scope: scope };
    const r = await send<User & { invitation?: Invitation }>(body);
    if (r.ok) onSaved(r.data, r.data.invitation);
  }
  return (
    <Frame title={user ? `Ubah ${user.name}` : "Undang admin"} onClose={onClose} width={600}
      foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="submit" form="pu-form" className="a-btn pri" disabled={sending}>{sending ? "Menyimpan…" : user ? "Simpan" : "Buat undangan"}</button>
      </>}>
      <form id="pu-form" className="pu-form" onSubmit={submit} noValidate>
        <div className="pu-row">
          <div className="a-field">
            <label htmlFor="pu-name">Nama <span className="req">*</span></label>
            <div className={"a-in" + (f.name ? " err" : "")}><input id="pu-name" autoFocus value={name} maxLength={120} onChange={(e) => setName(e.target.value)} /></div>
            <Err c={f.name} />
          </div>
          <div className="a-field">
            <label htmlFor="pu-email">Email {!user && <span className="req">*</span>}</label>
            {user ? <div className="a-in dis"><span>{user.email}</span></div> : (
              <div className={"a-in" + (f.email ? " err" : "")}><input id="pu-email" type="email" autoComplete="off" value={email} onChange={(e) => setEmail(e.target.value)} /></div>
            )}
            <Err c={f.email} />
          </div>
        </div>
        <RolePick roles={roles} value={roleIds} onChange={setRoleIds} err={f.role_ids} />
        <ScopePick canAll={canAll} all={all} ids={dbIds} onChange={(a, ids) => { setAll(a); setDbIds(ids); }} err={f.data_scope ?? f["data_scope.database_ids"]} />
        {!user && <p className="a-xs pu-note"><Icon id="i-info" />Admin baru mengatur kata sandi dan 2FA sendiri lewat tautan undangan. Tautan ditampilkan sekali setelah disimpan.</p>}
        {error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span className="tx">{error}</span></div>}
      </form>
    </Frame>
  );
}

function InviteDialog({ who, inv, onClose }: { who: string; inv: Invitation; onClose: () => void }) {
  const [copied, setCopied] = useState(false);
  return (
    <Frame title="Tautan undangan siap" onClose={onClose} width={560}
      foot={<button type="button" className="a-btn pri" onClick={onClose}>Selesai</button>}>
      <p className="a-sm" style={{ marginTop: 0 }}>Kirim tautan ini ke <b>{who}</b> lewat saluran resmi perusahaan. Tautan hanya ditampilkan sekali dan berlaku sampai {fdt(inv.expires_at)}.</p>
      <div className="pu-link">
        <span className="a-mono">{inv.url}</span>
        <button type="button" className="a-btn sec sm" onClick={() => navigator.clipboard?.writeText(inv.url).then(() => setCopied(true))}>
          <Icon id={copied ? "i-check" : "i-copy"} />{copied ? "Tersalin" : "Salin"}
        </button>
      </div>
      <p className="a-xs pu-note"><Icon id="i-lock" />Jangan bagikan di grup. Siapa pun yang membuka tautan ini bisa mengaktifkan akun admin tersebut.</p>
    </Frame>
  );
}

function StatusDialog({ u, to, onClose, onSaved }: { u: User; to: Status; onClose: () => void; onSaved: (u: User) => void }) {
  const fail = useAuthFail();
  const { send, sending, error } = useSubmit(`/api/bff/users/${u.id}`, fail, "PATCH", userErr);
  const text = to === "ACTIVE" ? ["Aktifkan", `${u.name} bisa masuk lagi dengan role dan cakupan data yang sama.`]
    : to === "SUSPENDED" ? ["Tangguhkan", `${u.name} langsung keluar dari semua sesi dan tidak bisa masuk sampai diaktifkan lagi.`]
      : ["Nonaktifkan", `${u.name} langsung keluar dari semua sesi. Pakai ini untuk admin yang sudah tidak bekerja di tim. Riwayatnya tetap ada di audit log.`];
  return (
    <Frame title={`${text[0]} ${u.name}?`} alert onClose={onClose} width={480}
      foot={<>
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="button" className={"a-btn " + (to === "ACTIVE" ? "pri" : "dan")} disabled={sending}
          onClick={async () => { const r = await send<User>({ status: to }); if (r.ok) onSaved(r.data); }}>{sending ? "Menyimpan…" : text[0]}</button>
      </>}>
      <p className="a-sm" style={{ margin: 0 }}>{text[1]}</p>
      {error && <div className="a-note err" role="alert" style={{ marginTop: 12 }}><Icon id="i-alert" /><span className="tx">{error}</span></div>}
    </Frame>
  );
}

function UserDrawer({ u, me, canEdit, onClose, onEdit, onStatus, onReinvite }: {
  u: User; me: string; canEdit: boolean; onClose: () => void; onEdit: () => void; onStatus: (s: Status) => void; onReinvite: () => void;
}) {
  const self = u.id === me;
  return (
    <Drawer label="Detail pengguna" title={u.name} chip={<UserStatus u={u} />} onClose={onClose}
      foot={canEdit ? (
        <div className="pu-dft">
          <button type="button" className="a-btn sec" onClick={onEdit}>Ubah</button>
          {!self && u.status === "ACTIVE" && u.invitation_pending && <button type="button" className="a-btn sec" onClick={onReinvite}>Buat ulang undangan</button>}
          <span className="a-sp" />
          {!self && u.status !== "ACTIVE" && <button type="button" className="a-btn pri" onClick={() => onStatus("ACTIVE")}>Aktifkan</button>}
          {!self && u.status === "ACTIVE" && <button type="button" className="a-btn gho" onClick={() => onStatus("SUSPENDED")}>Tangguhkan</button>}
          {!self && u.status !== "DEACTIVATED" && <button type="button" className="a-btn dan-o" onClick={() => onStatus("DEACTIVATED")}>Nonaktifkan</button>}
        </div>
      ) : undefined}>
      <dl className="a-kv">
        <dt>Email</dt><dd>{u.email}</dd>
        <dt>Role</dt><dd>{u.roles.map((r) => r.name).join(", ") || "—"}</dd>
        <dt>Cakupan data</dt><dd>{scopeText(u)}</dd>
        <dt>2FA</dt><dd>{u.totp_enabled ? "Aktif" : "Belum diatur"}</dd>
        <dt>Terakhir masuk</dt><dd>{u.last_login_at ? fdt(u.last_login_at) : "Belum pernah"}</dd>
      </dl>
      {self && canEdit && <p className="a-xs pu-note"><Icon id="i-info" />Ini akun Anda. Status, role, dan cakupan data akun sendiri hanya bisa diubah admin lain.</p>}
    </Drawer>
  );
}

// ---------- tab pengguna ----------

function UsersTab({ me, canEdit, canAll, roles, toast }: { me: string; canEdit: boolean; canAll: boolean; roles: Role[]; toast: (t: Toast) => void }) {
  const fail = useAuthFail();
  const [page, setPage] = useState(1);
  const [data, setData] = useState<{ items: User[]; total: number } | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [open, setOpen] = useState<User | null>(null);
  const [dialog, setDialog] = useState<null | { kind: "new" } | { kind: "edit"; u: User } | { kind: "status"; u: User; to: Status } | { kind: "invite"; who: string; inv: Invitation }>(null);

  const load = useCallback(() => {
    request<{ data: User[]; meta: { total: number } }>("GET", `/api/bff/users?page=${page}&page_size=${PAGE_SIZE}`)
      .then((r) => { setData({ items: r.data, total: r.meta.total }); setError(null); })
      .catch((e) => { if (!fail(e)) setError(errText(e)); });
  }, [page, fail]);
  useEffect(load, [load]);

  const replace = (u: User) => {
    setData((d) => d && { ...d, items: d.items.map((x) => (x.id === u.id ? u : x)) });
    setOpen((o) => (o?.id === u.id ? u : o));
  };
  async function reinvite(u: User) {
    try {
      const r = await request<{ data: Invitation }>("POST", `/api/bff/users/${u.id}/invitation`, {}, { "idempotency-key": crypto.randomUUID() });
      setDialog({ kind: "invite", who: u.name, inv: r.data });
    } catch (e) {
      if (!fail(e)) toast({ text: isApiError(e) && e.code === "CONFLICT" ? "Admin ini sudah menerima undangan atau tidak aktif." : userErr(e), err: true });
    }
  }
  const last = data ? Math.max(1, Math.ceil(data.total / PAGE_SIZE)) : 1;

  return (
    <>
      <div className="pu-bar">
        <span className="a-sm">{data ? `${num.format(data.total)} admin` : ""}</span>
        <span className="a-sp" />
        {canEdit && <button type="button" className="a-btn pri" onClick={() => setDialog({ kind: "new" })}><Icon id="i-plus" />Undang admin</button>}
      </div>
      {error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span className="tx">{error}</span></div>}
      {!data ? (!error && <div className="a-card o-skel" aria-busy="true"><p className="a-sm">Memuat pengguna…</p></div>) : (
        <div className="a-card pu-card">
          <div className="a-tbl-wrap"><table className="a-tbl pu-tbl">
            <thead><tr><th>Nama</th><th>Role</th><th>Cakupan data</th><th>Status</th><th>2FA</th><th>Terakhir masuk</th></tr></thead>
            <tbody>{data.items.map((u) => (
              <tr key={u.id} aria-selected={open?.id === u.id} tabIndex={0} onClick={() => setOpen(u)}
                onKeyDown={(k) => (k.key === "Enter" || k.key === " ") && (k.preventDefault(), setOpen(u))}>
                <td><b className="pu-n">{u.name}{u.id === me && <span className="pu-you">Anda</span>}</b><span className="pu-sub">{u.email}</span></td>
                <td>{u.roles.map((r) => r.name).join(", ") || <span className="mu">—</span>}</td>
                <td className="pu-scope">{scopeText(u)}</td>
                <td><UserStatus u={u} /></td>
                <td>{u.totp_enabled ? <span className="a-st ok"><Icon id="i-check" />Aktif</span> : <span className="mu">Belum</span>}</td>
                <td className="pu-t">{u.last_login_at ? fdt(u.last_login_at) : <span className="mu">Belum pernah</span>}</td>
              </tr>
            ))}</tbody>
          </table></div>
          <div className="a-tbl-ft">
            <span>Menampilkan {num.format((page - 1) * PAGE_SIZE + 1)}–{num.format((page - 1) * PAGE_SIZE + data.items.length)} dari {num.format(data.total)} admin</span>
            <span className="a-sp" />
            {data.total > PAGE_SIZE && (
              <nav className="a-pg" aria-label="Halaman pengguna">
                <button type="button" disabled={page <= 1} aria-label="Halaman sebelumnya" onClick={() => setPage(page - 1)}><Icon id="i-chev-l" /></button>
                <button type="button" aria-current="page">{page}</button>
                <button type="button" disabled={page >= last} aria-label="Halaman berikutnya" onClick={() => setPage(page + 1)}><Icon id="i-chev-r" /></button>
              </nav>
            )}
          </div>
        </div>
      )}
      {open && <UserDrawer u={open} me={me} canEdit={canEdit} onClose={() => setOpen(null)} onEdit={() => setDialog({ kind: "edit", u: open })}
        onStatus={(to) => setDialog({ kind: "status", u: open, to })} onReinvite={() => reinvite(open)} />}
      {dialog?.kind === "new" && <UserDialog user={null} roles={roles} canAll={canAll} onClose={() => setDialog(null)}
        onSaved={(u, inv) => { load(); setDialog(inv ? { kind: "invite", who: u.name, inv } : null); toast({ text: `${u.name} ditambahkan.` }); }} />}
      {dialog?.kind === "edit" && <UserDialog user={dialog.u} roles={roles} canAll={canAll} onClose={() => setDialog(null)}
        onSaved={(u) => { replace(u); setDialog(null); toast({ text: `${u.name} disimpan.` }); }} />}
      {dialog?.kind === "status" && <StatusDialog u={dialog.u} to={dialog.to} onClose={() => setDialog(null)}
        onSaved={(u) => { replace(u); setDialog(null); toast({ text: `${u.name}: ${STATUS[u.status][1].toLowerCase()}.` }); }} />}
      {dialog?.kind === "invite" && <InviteDialog who={dialog.who} inv={dialog.inv} onClose={() => setDialog(null)} />}
    </>
  );
}

// ---------- tab role ----------

const groupOf = (code: string) => code.split(/[:.]/)[0];
// Nama kelompok izin untuk tampilan; kelompok baru yang belum dipetakan tampil dari kodenya.
const PERM_GROUP: Record<string, string> = {
  accurate: "Accurate", admin_users: "Pengguna admin", approvals: "Persetujuan", audit_logs: "Audit log",
  dashboard: "Overview", delivery_orders: "Delivery order", eligible_products: "Produk program",
  excluded_customers: "Customer dikecualikan", mappings: "Customer mapping", members: "Member",
  point_ledger: "Ledger poin", point_rules: "Program poin", points: "Poin", redemptions: "Penukaran",
  reports: "Laporan", reward_stock: "Stok reward", rewards: "Reward", settings: "Konfigurasi",
  sync_logs: "Log sinkron", unclaimed: "Transaksi belum diklaim",
};
const groupName = (g: string) => PERM_GROUP[g] ?? g.replace(/_/g, " ");

function PermList({ perms, catalog }: { perms: string[]; catalog: Perm[] }) {
  const desc = useMemo(() => new Map(catalog.map((p) => [p.code, p.description])), [catalog]);
  const groups = useMemo(() => {
    const m = new Map<string, string[]>();
    for (const p of perms) m.set(groupOf(p), [...(m.get(groupOf(p)) ?? []), p]);
    return [...m.entries()].sort((a, b) => groupName(a[0]).localeCompare(groupName(b[0])));
  }, [perms]);
  if (perms.length === 0) return <p className="a-sm">Role ini belum punya izin.</p>;
  return (
    <div className="pu-perms">
      {groups.map(([g, list]) => (
        <div key={g}><span className="a-xs pu-g">{groupName(g)}</span>
          <ul>{list.map((p) => <li key={p}>{desc.get(p) ?? p}<span className="a-mono">{p}</span></li>)}</ul></div>
      ))}
    </div>
  );
}

function RoleDialog({ role, catalog, mine, onClose, onSaved }: {
  role: Role | null; catalog: Perm[]; mine: Set<string>; onClose: () => void; onSaved: (r: Role) => void;
}) {
  const fail = useAuthFail();
  const { send, sending, error, fields } = useSubmit(role ? `/api/bff/roles/${role.id}` : "/api/bff/roles", fail, role ? "PUT" : "POST", userErr);
  const [name, setName] = useState(role?.name ?? "");
  const [code, setCode] = useState(role?.code ?? "");
  const [desc, setDesc] = useState(role?.description ?? "");
  const [perms, setPerms] = useState<string[]>(role?.permissions ?? []);
  const [q, setQ] = useState("");
  const groups = useMemo(() => {
    const t = q.trim().toLowerCase();
    const m = new Map<string, Perm[]>();
    for (const p of catalog) {
      if (t && !p.code.includes(t) && !p.description.toLowerCase().includes(t)) continue;
      m.set(groupOf(p.code), [...(m.get(groupOf(p.code)) ?? []), p]);
    }
    return [...m.entries()].sort((a, b) => groupName(a[0]).localeCompare(groupName(b[0])));
  }, [catalog, q]);
  const toggle = (c: string, on: boolean) => setPerms((l) => (on ? [...l, c] : l.filter((x) => x !== c)));
  const f = fields;

  return (
    <Frame title={role ? `Ubah role ${role.name}` : "Buat role"} onClose={onClose} width={680}
      foot={<>
        <span className="a-sm pu-cnt">{num.format(perms.length)} izin dipilih</span>
        <span className="a-sp" />
        <button type="button" className="a-btn gho" onClick={onClose}>Batal</button>
        <button type="submit" form="pr-form" className="a-btn pri" disabled={sending}>{sending ? "Menyimpan…" : "Simpan"}</button>
      </>}>
      <form id="pr-form" className="pu-form" noValidate onSubmit={async (e) => {
        e.preventDefault();
        const r = await send<Role>({ code: code.trim().toUpperCase(), name: name.trim(), description: desc.trim() || null, permissions: perms });
        if (r.ok) onSaved(r.data);
      }}>
        <div className="pu-row">
          <div className="a-field">
            <label htmlFor="pr-name">Nama role <span className="req">*</span></label>
            <div className={"a-in" + (f.name ? " err" : "")}><input id="pr-name" autoFocus value={name} maxLength={80} onChange={(e) => setName(e.target.value)} /></div>
            <Err c={f.name} />
          </div>
          <div className="a-field">
            <label htmlFor="pr-code">Kode <span className="req">*</span></label>
            <div className={"a-in" + (f.code ? " err" : "")}><input id="pr-code" className="a-mono" value={code} maxLength={60}
              onChange={(e) => setCode(e.target.value.toUpperCase().replace(/[^A-Z_]/g, "_"))} /></div>
            {f.code ? <Err c={f.code} /> : <span className="hint">Huruf besar dan garis bawah, mis. ADMIN_GUDANG</span>}
          </div>
        </div>
        <div className="a-field">
          <label htmlFor="pr-desc">Keterangan</label>
          <div className={"a-in" + (f.description ? " err" : "")}><input id="pr-desc" value={desc} maxLength={300} onChange={(e) => setDesc(e.target.value)} /></div>
          <Err c={f.description} />
        </div>
        <fieldset className="pu-set">
          <legend>Izin <span className="req">*</span></legend>
          <label className="a-in pu-psearch"><Icon id="i-search" /><input type="search" placeholder="Cari izin" aria-label="Cari izin" value={q} onChange={(e) => setQ(e.target.value)} /></label>
          <div className="pu-pgrid">
            {groups.map(([g, list]) => (
              <div key={g} className="pu-pg">
                <span className="a-xs pu-g">{groupName(g)}</span>
                {list.map((p) => {
                  const own = mine.has(p.code);
                  return (
                    <label key={p.code} className={"pu-check" + (own ? "" : " off")} title={own ? undefined : "Anda tidak memegang izin ini, jadi tidak bisa memberikannya"}>
                      <input type="checkbox" disabled={!own && !perms.includes(p.code)} checked={perms.includes(p.code)} onChange={(e) => toggle(p.code, e.target.checked)} />
                      <span><b>{p.description}</b><small className="a-mono">{p.code}</small></span>
                    </label>
                  );
                })}
              </div>
            ))}
          </div>
          <Err c={f.permissions} />
        </fieldset>
        {error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span className="tx">{error}</span></div>}
      </form>
    </Frame>
  );
}

function RolesTab({ canEdit, mine, roles, catalog, reload, toast }: {
  canEdit: boolean; mine: Set<string>; roles: Role[]; catalog: Perm[]; reload: () => void; toast: (t: Toast) => void;
}) {
  const [open, setOpen] = useState<Role | null>(null);
  const [dialog, setDialog] = useState<null | { role: Role | null }>(null);
  return (
    <>
      <div className="pu-bar">
        <span className="a-sm">{num.format(roles.length)} role. Izin admin = gabungan izin semua role-nya.</span>
        <span className="a-sp" />
        {canEdit && <button type="button" className="a-btn pri" onClick={() => setDialog({ role: null })}><Icon id="i-plus" />Buat role</button>}
      </div>
      <div className="a-card pu-card">
        <div className="a-tbl-wrap"><table className="a-tbl pu-tbl">
          <thead><tr><th>Role</th><th>Keterangan</th><th className="n">Izin</th></tr></thead>
          <tbody>{roles.map((r) => (
            <tr key={r.id} aria-selected={open?.id === r.id} tabIndex={0} onClick={() => setOpen(r)}
              onKeyDown={(k) => (k.key === "Enter" || k.key === " ") && (k.preventDefault(), setOpen(r))}>
              <td><b className="pu-n">{r.name}</b><span className="pu-sub a-mono">{r.code}</span></td>
              <td className="pu-desc">{r.description ?? <span className="mu">—</span>}</td>
              <td className="n">{num.format(r.permissions.length)}</td>
            </tr>
          ))}</tbody>
        </table></div>
      </div>
      {open && (
        <Drawer label="Detail role" title={open.name} chip={<span className="a-mono pu-chip">{open.code}</span>} onClose={() => setOpen(null)} wide
          foot={canEdit ? <button type="button" className="a-btn sec" onClick={() => setDialog({ role: open })}>Ubah role</button> : undefined}>
          {open.description && <p className="a-sm" style={{ marginTop: 0 }}>{open.description}</p>}
          <div className="a-sec" style={{ marginTop: 8 }}><span className="a-xs">{num.format(open.permissions.length)} izin</span>
            <PermList perms={open.permissions} catalog={catalog} /></div>
        </Drawer>
      )}
      {dialog && <RoleDialog role={dialog.role} catalog={catalog} mine={mine} onClose={() => setDialog(null)}
        onSaved={(r) => { setDialog(null); setOpen((o) => (o ? r : o)); reload(); toast({ text: `Role ${r.name} disimpan.` }); }} />}
    </>
  );
}

// ---------- halaman ----------

export function PenggunaScreen({ meId, canEdit, allDatabases, permissions }: {
  meId: string; canEdit: boolean; allDatabases: boolean; permissions: string[];
}) {
  const fail = useAuthFail();
  const [toastEl, toast] = useToast();
  const [tab, setTab] = useState<"USERS" | "ROLES">("USERS");
  const [roles, setRoles] = useState<Role[] | null>(null);
  const [catalog, setCatalog] = useState<Perm[]>([]);
  const [error, setError] = useState<string | null>(null);
  const mine = useMemo(() => new Set(permissions), [permissions]);

  const loadRoles = useCallback(() => {
    request<{ data: Role[] }>("GET", "/api/bff/roles").then((r) => setRoles(r.data)).catch((e) => { if (!fail(e)) setError(errText(e)); });
  }, [fail]);
  useEffect(() => {
    loadRoles();
    request<{ data: Perm[] }>("GET", "/api/bff/permissions").then((r) => setCatalog(r.data)).catch((e) => { fail(e); });
  }, [loadRoles, fail]);

  return (
    <div className="pu">
      {toastEl}
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Pengguna & role</h1>
          <p className="a-sm">Akun admin web, role, dan cakupan data. Setiap perubahan tercatat di audit log.</p>
        </div>
      </div>
      <div className="a-tabs" role="tablist" aria-label="Pengguna atau role">
        <button type="button" role="tab" aria-selected={tab === "USERS"} onClick={() => setTab("USERS")}>Pengguna</button>
        <button type="button" role="tab" aria-selected={tab === "ROLES"} onClick={() => setTab("ROLES")}>Role{roles && <span className="n">{num.format(roles.length)}</span>}</button>
      </div>
      {error && <div className="a-note err" role="alert"><Icon id="i-alert" /><span className="tx">{error}</span></div>}
      {!roles ? (!error && <div className="a-card o-skel" aria-busy="true"><p className="a-sm">Memuat…</p></div>)
        : tab === "USERS" ? <UsersTab me={meId} canEdit={canEdit} canAll={allDatabases} roles={roles} toast={toast} />
          : <RolesTab canEdit={canEdit} mine={mine} roles={roles} catalog={catalog} reload={loadRoles} toast={toast} />}
      {!canEdit && <p className="a-xs pu-ro">Anda hanya bisa melihat. Mengundang atau mengubah admin dan role butuh izin Kelola pengguna admin.</p>}
    </div>
  );
}
