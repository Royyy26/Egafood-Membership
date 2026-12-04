"""Pemeriksa kontrak API Bagian 3.3 (dokumen 19 §8).

Jalankan dari folder backend/api:  python validate_openapi.py
Butuh: PyYAML, jsonschema. Keluar dengan kode 1 jika ada pemeriksaan gagal.
"""
import pathlib
import re
import sys

import yaml
from jsonschema import Draft202012Validator

HERE = pathlib.Path(__file__).resolve().parent
SQL_DIR = HERE.parent / "migrations"
DOC = HERE.parents[1] / "docs" / "19-phase-3-3-kontrak-api.md"
METHODS = ("get", "post", "put", "patch", "delete")

spec = yaml.safe_load((HERE / "openapi.yaml").read_text(encoding="utf-8"))
perm = yaml.safe_load((HERE / "permissions.yaml").read_text(encoding="utf-8"))
results = []


def check(name, problems):
    results.append((name, problems))


def resolve(ref):
    node = spec
    for part in ref.lstrip("#/").split("/"):
        node = node[part]
    return node


def walk(node, fn, path=""):
    fn(node, path)
    if isinstance(node, dict):
        for k, v in node.items():
            walk(v, fn, f"{path}/{k}")
    elif isinstance(node, list):
        for i, v in enumerate(node):
            walk(v, fn, f"{path}[{i}]")


def ops():
    for p, item in spec["paths"].items():
        for m in METHODS:
            if m in item:
                yield p, m, item[m], item


def deref(x):
    return resolve(x["$ref"]) if isinstance(x, dict) and "$ref" in x else x


# 1. Versi dan struktur dasar
check("Versi OpenAPI 3.1 dan servers /api/v1",
      [] if spec.get("openapi") == "3.1.0" and spec["servers"][0]["url"] == "/api/v1" else ["versi/servers salah"])

# 2. Semua $ref internal bisa diresolusi
bad = []
def _ref(n, p):
    if isinstance(n, dict) and "$ref" in n:
        try:
            resolve(n["$ref"])
        except KeyError:
            bad.append(f"{p}: {n['$ref']}")
walk(spec, _ref)
check("Semua $ref terresolusi", bad)

# 3. operationId ada dan unik
ids = [o.get("operationId") for _, _, o, _ in ops()]
check("operationId ada dan unik",
      [f"kosong di {p} {m}" for p, m, o, _ in ops() if not o.get("operationId")]
      + sorted({i for i in ids if ids.count(i) > 1}))

# 4. Parameter path cocok dengan template
bad = []
for p, m, o, item in ops():
    declared = {deref(x)["name"] for x in item.get("parameters", []) + o.get("parameters", [])
                if deref(x)["in"] == "path"}
    wanted = set(re.findall(r"{(\w+)}", p))
    if declared != wanted:
        bad.append(f"{m.upper()} {p}: template {sorted(wanted)} vs deklarasi {sorted(declared)}")
check("Parameter path sesuai template", bad)

# 5. Semua skema valid JSON Schema 2020-12
bad = []
for name, sch in spec["components"]["schemas"].items():
    try:
        Draft202012Validator.check_schema(sch)
    except Exception as e:  # noqa: BLE001
        bad.append(f"{name}: {str(e).splitlines()[0]}")
check("Skema komponen valid JSON Schema 2020-12", bad)

# 6. Keamanan: hanya endpoint publik yang tanpa security, audiens tidak tertukar
PUBLIC = {"memberSendOtp", "memberVerifyOtp", "memberRegister", "memberLogin", "memberRefresh",
          "adminLogin", "adminVerify2fa", "adminRefresh", "adminAcceptInvitation", "adminAccurateOauthCallback",
          "adminLocalPasswordReset", "getRewardImage"}
bad = []
for p, m, o, _ in ops():
    sec = [list(s.keys())[0] for s in o.get("security", spec.get("security", []))]
    oid = o["operationId"]
    if oid in PUBLIC:
        if sec:
            bad.append(f"{oid} publik tapi diberi security")
        continue
    want = "adminBearer" if p.startswith("/admin/") else "memberBearer"
    if sec != [want]:
        bad.append(f"{oid}: security {sec}, harusnya [{want}]")
check("Security per audiens (member/admin) dan daftar endpoint publik", bad)

# 7. Izin admin ada di katalog
NO_PERM = {"adminLogin", "adminVerify2fa", "adminRefresh", "adminLogout", "adminMe",
           "adminAccurateOauthCallback", "adminListReasonCodes", "adminAcceptInvitation", "adminLocalPasswordReset"}
bad, used = [], set()
for p, m, o, _ in ops():
    if not p.startswith("/admin/"):
        if "x-permission" in o:
            bad.append(f"{o['operationId']}: endpoint member tidak memakai izin admin")
        continue
    xp = o.get("x-permission")
    if o["operationId"] in NO_PERM:
        if xp:
            bad.append(f"{o['operationId']}: tidak perlu x-permission")
        continue
    if not xp:
        bad.append(f"{o['operationId']}: x-permission kosong")
    elif xp.startswith("per-action"):
        continue
    elif xp.startswith("any-of:"):  # salah satu izin cukup (admin.RequireAny)
        for c in (x.strip() for x in xp[len("any-of:"):].split(",")):
            if c not in perm["permissions"]:
                bad.append(f"{o['operationId']}: {c} tidak ada di katalog")
            used.add(c)
    elif xp not in perm["permissions"]:
        bad.append(f"{o['operationId']}: {xp} tidak ada di katalog")
    else:
        used.add(xp)
regex = re.compile(r"^[a-z_.]+:[a-z_]+$")
bad += [f"kode tidak cocok CHECK permissions.code: {c}" for c in perm["permissions"] if not regex.match(c)]
check("x-permission ada di katalog izin dan formatnya cocok skema", bad)

# 8. Template role dan checker hanya memakai izin dari katalog; setiap jenis pengajuan punya checker
action_enum = spec["components"]["schemas"]["ApprovalActionType"]["enum"]
bad = [f"{r}: {c}" for r, cs in perm["role_templates"].items() for c in cs if c not in perm["permissions"]]
bad += [f"checker {a}: {c}" for a, c in perm["approval_checker_permission"].items() if c not in perm["permissions"]]
bad += [f"jenis pengajuan tanpa checker: {a}" for a in action_enum if a not in perm["approval_checker_permission"]]
for a, c in perm["approval_checker_permission"].items():
    if not any(c in cs for cs in perm["role_templates"].values()):
        bad.append(f"tidak ada role template yang bisa menjadi checker {a}")
check("Template role dan izin checker konsisten", bad)

# 9. Aksi maker-checker dan penukaran member memerlukan Idempotency-Key.
#    Beberapa perubahan program hanya membuat pengajuan bila program sudah berlaku;
#    kontraknya mengizinkan header opsional untuk penyuntingan draf.
bad = []
for p, m, o, item in ops():
    needs = "x-approval" in o or o["operationId"] == "memberRedeem"
    idem = next((deref(x) for x in item.get("parameters", []) + o.get("parameters", [])
                 if deref(x).get("name") == "Idempotency-Key"), None)
    if needs and idem is None:
        bad.append(f"{o['operationId']} tanpa Idempotency-Key wajib")
    elif needs and not idem.get("required"):
        conditional = (
            "x-approval" in o
            and "200" in o["responses"]
            and "202" in o["responses"]
            and "wajib" in idem.get("description", "").lower()
        )
        if not conditional:
            bad.append(f"{o['operationId']} memiliki Idempotency-Key yang tidak wajib")
    if o.get("x-approval", "").startswith("always") and "202" not in o["responses"]:
        bad.append(f"{o['operationId']} selalu maker-checker tapi tidak ada respons 202")
check("Idempotency-Key dan respons 202 untuk aksi maker-checker", bad)

# 10. Respons error memakai ErrorEnvelope
bad = []
for p, m, o, _ in ops():
    for code, r in o["responses"].items():
        if code[0] in "45":
            sch = deref(r).get("content", {}).get("application/json", {}).get("schema", {})
            if sch.get("$ref") != "#/components/schemas/ErrorEnvelope":
                bad.append(f"{o['operationId']} {code}")
check("Respons 4xx/5xx memakai ErrorEnvelope", bad)

# 11. Tidak ada ID internal (integer) yang keluar
ALLOWED_INT_IDS = {"accurate_db_id", "accurate_id"}  # ID database / dokumen di Accurate, bukan ID internal kita
bad = []
def _ids(n, p):
    if isinstance(n, dict) and isinstance(n.get("properties"), dict):
        for k, v in n["properties"].items():
            if (k == "id" or k.endswith("_id")) and k not in ALLOWED_INT_IDS:
                t = v.get("type")
                if t == "integer" or (isinstance(t, list) and "integer" in t):
                    bad.append(f"{p}/{k}")
walk(spec, _ids)
for p, m, o, item in ops():
    for x in item.get("parameters", []) + o.get("parameters", []):
        x = deref(x)
        if x["name"].endswith("_id") and x.get("schema", {}).get("type") == "integer":
            bad.append(f"{o['operationId']} parameter {x['name']}")
check("Tidak ada ID internal integer di respons atau parameter", bad)

# 12. Enum API sama dengan CHECK skema (semua migrasi di backend/migrations)
sql_files = sorted(SQL_DIR.glob("00*.sql"))
checks = {}
for f in sql_files:
    text = re.sub(r"--[^\n]*", "", f.read_text(encoding="utf-8").split("-- +goose Down")[0])
    table = None
    for tok in re.finditer(r"(?:CREATE TABLE|ALTER TABLE)\s+(\w+)|CHECK\s*\(\s*(\w+)\s+IN\s*\(([^)]*)\)", text, re.S):
        if tok.group(1):
            table = tok.group(1)
        else:
            checks[f"{table}.{tok.group(2)}"] = set(re.findall(r"'([^']+)'", tok.group(3)))

S = spec["components"]["schemas"]
def enum_of(path):
    node = spec
    for part in path.split("/"):
        node = deref(node)[part] if part else node
    node = deref(node)
    return {e for e in node["enum"] if e is not None}

send_otp_purpose = ("paths//auth/send-otp/post/requestBody/content/application~json/schema/properties/purpose")
PAIRS = [
    ("components/schemas/RedemptionStatus", "redemptions.status", "eq"),
    ("components/schemas/MappingStatus", "membership_customer_mappings.status", "eq"),
    ("components/schemas/AccrualState", "point_accruals.state", "eq"),
    ("components/schemas/ApprovalActionType", "approval_requests.action_type", "eq"),
    ("components/schemas/ApprovalStatus", "approval_requests.status", "eq"),
    # MembershipCategory: kode dari tabel member_categories (dokumen 51), bukan CHECK; tidak dipasangkan.
    ("components/schemas/SyncEntity", "sync_cursors.entity", "eq"),
    ("components/schemas/MemberLedgerEntry/properties/entry_type", "point_ledger.entry_type", "eq"),
    ("components/schemas/MemberLedgerEntry/properties/bucket", "point_ledger.bucket", "eq"),
    ("components/schemas/AccurateAccount/properties/auth_type", "accurate_accounts.auth_type", "eq"),
    ("components/schemas/AccurateAccount/properties/connection_status", "accurate_accounts.connection_status", "eq"),
    ("components/schemas/AccurateDatabase/properties/discovery_status", "accurate_databases.discovery_status", "eq"),
    ("components/schemas/AccurateDatabase/properties/integration_status", "accurate_databases.integration_status", "eq"),
    ("components/schemas/AccurateDatabase/properties/connection_status", "accurate_databases.connection_status", "eq"),
    ("components/schemas/AccurateDatabase/properties/point_processing_status", "accurate_databases.point_processing_status", "eq"),
    ("components/schemas/AccurateDatabase/properties/point_processing_pause_reason", "accurate_databases.point_processing_pause_reason", "eq"),
    ("components/schemas/SyncRun/properties/trigger_type", "sync_runs.trigger_type", "eq"),
    ("components/schemas/SyncRun/properties/status", "sync_runs.status", "eq"),
    ("components/schemas/AdminMappingSummary/properties/match_method", "membership_customer_mappings.match_method", "eq"),
    ("components/schemas/AdminDeliveryOrderSummary/properties/processing_status", "delivery_orders.processing_status", "eq"),
    ("components/schemas/AdminUser/properties/status", "admin_users.status", "eq"),
    ("components/schemas/AuditLogEntry/properties/actor_type", "audit_logs.actor_type", "eq"),
    ("components/schemas/MemberNotification/properties/category", "notifications.category", "eq"),
    ("components/schemas/MemberProfile/properties/account_status", "member_users.account_status", "subset"),
    ("components/schemas/MemberTransactionDetail/allOf/1/properties/hold_reason", "point_accruals.hold_reason", "eq"),
    ("components/schemas/AdminDeliveryOrderDetail/allOf/1/properties/accrual/properties/activation_basis", "loyalty_programs.activation_basis", "eq"),
    ("components/schemas/AdminDeliveryOrderDetail/allOf/1/properties/revisions/items/properties/change_type", "delivery_order_revisions.change_type", "eq"),
    ("paths//admin/reason-codes/get/parameters/0/schema/enum", "reason_codes.context", "eq"),
    ("paths//uploads/mapping-evidence/post/requestBody/content/application~json/schema/properties/content_type", "upload_tickets.content_type", "eq"),
]

def get_enum(path):
    # path segmen dipisah '/', segmen kosong diikuti nama path OpenAPI ("//auth/x" -> kunci "/auth/x")
    parts = path.split("/")
    node, i = spec, 0
    while i < len(parts):
        part = parts[i]
        if part == "" and i + 1 < len(parts):  # kunci path OpenAPI
            j = i + 1
            key = ""
            while j < len(parts) and not (key and ("/" + key) in node):
                key = key + "/" + parts[j] if key else parts[j]
                j += 1
            node = node["/" + key]
            i = j
            continue
        node = deref(node)
        part = part.replace("~json", "/json")
        node = node[int(part)] if isinstance(node, list) else node[part]
        i += 1
    node = deref(node)
    vals = node if isinstance(node, list) else node["enum"]
    return {v for v in vals if v is not None}

bad = []
PAIRS.append((send_otp_purpose, "otp_requests.purpose", "eq"))
for api_path, col, mode in PAIRS:
    try:
        api = get_enum(api_path)
    except (KeyError, IndexError, TypeError) as e:
        bad.append(f"{api_path}: tidak ditemukan ({e})")
        continue
    if col not in checks:
        bad.append(f"{col}: CHECK tidak ditemukan di SQL")
        continue
    db = checks[col]
    ok = api == db if mode == "eq" else api <= db
    if not ok:
        bad.append(f"{col}: API {sorted(api)} vs SQL {sorted(db)}")
check(f"Enum API sama dengan CHECK skema ({len(PAIRS)} pasangan)", bad)

# 13. Katalog kode error di dokumen 19 §4 sama dengan enum ErrorCode
bad = []
if DOC.exists():
    sec = DOC.read_text(encoding="utf-8").split("## 4.")[1].split("\n## ")[0]
    doc_codes = set(re.findall(r"^\|\s*`([A-Z_]+)`\s*\|", sec, re.M))
    api_codes = set(S["ErrorCode"]["enum"])
    bad += [f"di API, tidak di dokumen: {c}" for c in sorted(api_codes - doc_codes)]
    bad += [f"di dokumen, tidak di API: {c}" for c in sorted(doc_codes - api_codes)]
else:
    bad.append("dokumen 19 belum ada")
check("Kode error dokumen 19 §4 = enum ErrorCode", bad)

# Laporan
failed = 0
for name, problems in results:
    status = "LULUS" if not problems else "GAGAL"
    failed += bool(problems)
    print(f"[{status}] {name}")
    for pr in problems:
        print(f"         - {pr}")
n_ops = sum(1 for _ in ops())
print(f"\n{len(results) - failed} dari {len(results)} pemeriksaan lulus. "
      f"{len(spec['paths'])} path, {n_ops} operasi, {len(S)} skema, {len(perm['permissions'])} izin.")
sys.exit(1 if failed else 0)
