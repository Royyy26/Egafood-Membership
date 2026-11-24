"""Model acuan mesin poin (dokumen 20 §3–§4).

BUKAN kode aplikasi. File ini hanya memeriksa bahwa aturan di dokumen 20 menghasilkan angka
Contoh 1–5 Phase 1 dan skenario edge case di skenario.yaml, dan bahwa invarian ledger selalu terjaga.
Saat tahap I-3, skenario.yaml dipakai sebagai data uji tetap (golden test) untuk mesin poin Go.

Jalankan dari folder docs/20-mesin-poin:  python model_acuan.py
"""
import datetime
import pathlib
import sys
from decimal import ROUND_FLOOR, ROUND_HALF_UP, Decimal

import yaml

CENT = Decimal("0.01")


def money(x):
    return Decimal(str(x)).quantize(CENT, rounding=ROUND_HALF_UP)


# ---------------------------------------------------------------- §3.3 nilai dihitung
def eligible_amount(do, returns=()):
    """Mengembalikan (rincian baris, nilai dihitung sebelum retur, nilai retur, nilai dihitung akhir, perlu_tinjau)."""
    lines = []
    review = []
    for i, ln in enumerate(do["lines"], start=1):
        if ln.get("unit_price") is None:
            review.append(f"INCOMPLETE_DATA baris {i}")
            continue
        gross = money(Decimal(str(ln["qty"])) * Decimal(str(ln["unit_price"])))
        if ln.get("cash_discount") is not None:
            disc = money(ln["cash_discount"])
        else:
            disc = money(gross * Decimal(str(ln.get("disc_percent", 0))) / 100)
        lines.append({"no": i, "item": ln["item"], "qty": Decimal(str(ln["qty"])), "gross": gross,
                      "net": gross - disc, "eligible": bool(ln["eligible"]), "tax": ln.get("tax_amount")})
    if review:
        return None, None, None, None, review
    header = money(do.get("header_discount", 0))
    total_net = sum((l["net"] for l in lines), Decimal(0))
    for l in lines:
        l["alloc"] = money(header * l["net"] / total_net) if total_net else Decimal(0)
    rest = header - sum((l["alloc"] for l in lines), Decimal(0))
    if rest:  # sisa pembulatan ke baris neto terbesar (nomor terkecil jika sama)
        max(lines, key=lambda l: (l["net"], -l["no"]))["alloc"] += rest
    for l in lines:
        base = l["net"] - l["alloc"]
        if do.get("inclusive_tax") and l["eligible"]:
            if l["tax"] is None:
                review.append(f"INCOMPLETE_DATA pajak baris {l['no']}")
                continue
            base -= money(l["tax"])  # nilai pajak dari dokumen (TD-28), tanpa tarif di kode
        l["eligible_amount"] = base if l["eligible"] else Decimal(0)
    if review:
        return None, None, None, None, review
    before = sum((l["eligible_amount"] for l in lines), Decimal(0))
    ret_total = Decimal(0)
    for r in returns:
        remaining = Decimal(str(r["qty"]))
        for l in lines:
            if l["item"] != r["item"] or not l["eligible"] or remaining <= 0:
                continue
            take = min(remaining, l["qty"])
            ret_total += money(l["eligible_amount"] * take / l["qty"])  # proporsional, tanpa harga satuan dibulatkan
            remaining -= take
        if remaining > 0:
            review.append(f"RETURN_EXCEEDS_DO item {r['item']}")
    return lines, before, ret_total, max(before - ret_total, Decimal(0)), review


def target_points(amount, percent):
    return int((amount * Decimal(str(percent)) / 100).to_integral_value(rounding=ROUND_FLOOR))


# ---------------------------------------------------------------- §4 posting
class Member:
    def __init__(self, name):
        self.name = name
        self.bal = {"PENDING": 0, "AVAILABLE": 0, "DEBT": 0}
        self.lots = []  # dict(id, accrual, original, remaining, expired)


class Book:
    def __init__(self):
        self.members, self.accruals, self.ledger = {}, {}, []
        self.lot_seq = 0

    def member(self, name):
        return self.members.setdefault(name, Member(name))

    # -- ledger dasar: satu baris = satu bucket, saldo sebelum/sesudah (CHECK skema)
    def post(self, m, entry, bucket, pts, acc, step):
        if pts == 0:
            return
        before = m.bal[bucket]
        after = before + pts
        if after < 0:
            raise AssertionError(f"saldo {bucket} {m.name} negatif: {before} {pts:+}")
        m.bal[bucket] = after
        row = {"member": m.name, "entry": entry, "bucket": bucket, "points": pts, "accrual": acc,
               "key": f"ACCRUAL:{step['accrual']}:E{step['eval']}:{step['seq']}"}
        step["seq"] += 1
        self.ledger.append(row)
        if bucket == "AVAILABLE" and pts > 0:
            self.lot_seq += 1
            m.lots.append({"id": self.lot_seq, "accrual": acc, "original": pts, "remaining": pts, "expired": 0})
        return row

    def consume(self, m, pts, only_accrual=None):
        """FIFO (lot tertua dulu). only_accrual: hanya lot milik accrual itu."""
        left = pts
        for lot in m.lots:
            if left == 0:
                break
            if only_accrual is not None and lot["accrual"] != only_accrual:
                continue
            take = min(left, lot["remaining"])
            lot["remaining"] -= take
            left -= take
        assert left == 0, "lot tidak cukup"

    # -- counter accrual = Σ ledger engine untuk accrual itu dan pemilik saat ini (§4.1)
    def counters(self, acc, member=None):
        """member=None: pemilik saat ini. Utang member lama tetap dihitung per (member, accrual) (§4.5)."""
        who = self.accruals[acc]["owner"] if member is None else member
        s = {"PENDING": 0, "AVAILABLE": 0, "DEBT": 0}
        for r in self.ledger:
            if r["accrual"] == acc and r["member"] == who:
                s[r["bucket"]] += r["points"]
        return s

    def offset_debt(self, m, step):
        """§4.5: utang poin dilunasi dari poin siap ditukar segera setelah ada."""
        for acc in self.accruals:  # utang tertua dulu; termasuk accrual yang sudah pindah pemilik (EC-C5)
            if m.bal["AVAILABLE"] == 0:
                return
            d = self.counters(acc, m.name)["DEBT"]
            o = min(d, m.bal["AVAILABLE"])
            if o:
                self.consume(m, o)
                self.post(m, "DEBT_OFFSET", "AVAILABLE", -o, acc, step)
                self.post(m, "DEBT_OFFSET", "DEBT", -o, acc, step)

    def reduce_available(self, m, acc, x, entry, step):
        """§4.4 urutan pengurangan poin siap ditukar milik satu accrual."""
        a = self.accruals[acc]
        own = sum(l["remaining"] for l in m.lots if l["accrual"] == acc)
        t = min(x, own)
        if t:
            self.consume(m, t, only_accrual=acc)
            self.post(m, entry, "AVAILABLE", -t, acc, step)
        x -= t
        expired = sum(l["expired"] for l in m.lots if l["accrual"] == acc) - a["absorbed"]
        ab = min(x, max(expired, 0))
        a["absorbed"] += ab  # bagian yang sudah kedaluwarsa: tanpa ledger (EC-R8)
        x -= ab
        if x:
            self.post(m, "DEBT_RECORDED", "DEBT", x, acc, step)
            self.offset_debt(m, step)

    def increase_available(self, m, acc, y, entry, step):
        a = self.accruals[acc]
        d = self.counters(acc, m.name)["DEBT"]
        r = min(y, d)
        if r:
            self.post(m, entry, "DEBT", -r, acc, step)  # lunasi utang accrual ini dulu
        y -= r
        w = min(y, a["absorbed"])
        a["absorbed"] -= w  # yang sudah kedaluwarsa tetap kedaluwarsa
        y -= w
        if y:
            self.post(m, entry, "AVAILABLE", y, acc, step)
            self.offset_debt(m, step)

    # -- §4.3 satu evaluasi accrual
    def evaluate(self, acc, target, state, owner=None):
        a = self.accruals.setdefault(acc, {"owner": owner, "target": 0, "state": None, "absorbed": 0, "eval": 0,
                                          "ever_posted": False})
        steps = []
        if owner != a["owner"] and a["owner"] is not None:  # EC-C5: pindah pemilik, dua sisi
            steps.append((a["owner"], 0, "REVERSED"))
        steps.append((owner, target, state))
        a["eval"] += 1
        step = {"accrual": acc, "eval": a["eval"], "seq": 1}
        n_before = len(self.ledger)
        for who, tgt, st in steps:
            if who != a["owner"]:
                a["owner"], a["absorbed"], a["ever_posted"] = who, 0, False
            a["target"], a["state"] = tgt, st
            if who is None or st in ("UNCLAIMED", "EXPIRED_UNCLAIMED"):
                continue
            m = self.member(who)
            c = self.counters(acc)
            want_p = tgt if st in ("PENDING", "ON_HOLD") else 0
            want_a = tgt if st in ("AVAILABLE", "ADJUSTED") else 0  # ADJUSTED tetap bucket available
            cur_a = c["AVAILABLE"] - c["DEBT"] - a["absorbed"]
            dp, da = want_p - c["PENDING"], want_a - cur_a
            if dp < 0 < da:  # aktivasi
                mv = min(-dp, da)
                self.post(m, "ACTIVATION", "PENDING", -mv, acc, step)
                self.increase_available(m, acc, mv, "ACTIVATION", step)
                dp += mv
                da -= mv
            elif da < 0 < dp:  # deaktivasi (B6.3)
                mv = min(-da, dp)
                self.reduce_available(m, acc, mv, "DEACTIVATION", step)
                self.post(m, "DEACTIVATION", "PENDING", mv, acc, step)
                dp -= mv
                da += mv
            kind_up = "EARNING" if not a["ever_posted"] else "ADJUSTMENT"
            kind_down = "REVERSAL" if tgt == 0 else "ADJUSTMENT"
            if dp > 0:
                self.post(m, kind_up, "PENDING", dp, acc, step)
            elif dp < 0:
                self.post(m, kind_down, "PENDING", dp, acc, step)
            if da > 0:
                self.increase_available(m, acc, da, kind_up, step)
            elif da < 0:
                self.reduce_available(m, acc, -da, kind_down, step)
            if len(self.ledger) > n_before:
                a["ever_posted"] = True
        if len(self.ledger) == n_before:
            a["eval"] -= 1  # tidak ada posting: nomor evaluasi tidak dipakai (§4.6)
        return self.ledger[n_before:]

    def redeem(self, who, pts):
        m = self.member(who)
        assert m.bal["AVAILABLE"] >= pts and m.bal["DEBT"] == 0
        self.consume(m, pts)
        m.bal["AVAILABLE"] -= pts
        self.ledger.append({"member": who, "entry": "REDEMPTION", "bucket": "AVAILABLE", "points": -pts,
                            "accrual": None, "key": f"REDEMPTION:{len(self.ledger)}"})

    def expire_lots_of(self, who, acc):
        m = self.member(who)
        for lot in m.lots:
            if lot["accrual"] == acc and lot["remaining"]:
                pts = lot["remaining"]
                lot["expired"] += pts
                lot["remaining"] = 0
                m.bal["AVAILABLE"] -= pts
                self.ledger.append({"member": who, "entry": "EXPIRATION", "bucket": "AVAILABLE", "points": -pts,
                                    "accrual": None, "key": f"EXPIRY:{lot['id']}"})

    # -- §4.7 invarian
    def check_invariants(self):
        bad = []
        for m in self.members.values():
            for b in m.bal:
                s = sum(r["points"] for r in self.ledger if r["member"] == m.name and r["bucket"] == b)
                if s != m.bal[b]:
                    bad.append(f"{m.name} {b}: saldo {m.bal[b]} ≠ Σ ledger {s}")
                if m.bal[b] < 0:
                    bad.append(f"{m.name} {b} negatif")
            lots = sum(l["remaining"] for l in m.lots)
            if lots != m.bal["AVAILABLE"]:
                bad.append(f"{m.name}: Σ sisa lot {lots} ≠ available {m.bal['AVAILABLE']}")
        for acc, a in self.accruals.items():
            if a["owner"] is None or a["state"] in ("UNCLAIMED", "EXPIRED_UNCLAIMED"):
                continue
            c = self.counters(acc)
            net = c["PENDING"] + c["AVAILABLE"] - c["DEBT"] - a["absorbed"]
            if net != a["target"]:
                bad.append(f"{acc}: posted bersih {net} ≠ target {a['target']}")
        for m in self.members.values():
            per = [self.counters(acc, m.name)["DEBT"] for acc in self.accruals]
            if any(d < 0 for d in per) or sum(per) != m.bal["DEBT"]:
                bad.append(f"{m.name}: utang per accrual {per} tidak cocok dengan saldo DEBT {m.bal['DEBT']}")
        keys = [r["key"] for r in self.ledger]
        if len(keys) != len(set(keys)):
            bad.append("idempotency_key ganda")
        return bad


# ---------------------------------------------------------------- runner skenario
def run(sc):
    problems = []
    book = Book()
    for i, st in enumerate(sc["steps"], start=1):
        op = st["op"]
        if op == "amount":
            _, before, ret, final, review = eligible_amount(st["do"], st.get("returns", []))
            exp = st["expect"]
            if "review" in exp:
                if not any(exp["review"] in r for r in review):
                    problems.append(f"langkah {i}: harap {exp['review']}, dapat {review}")
                continue
            got = {"eligible_before_returns": str(before), "returned": str(ret), "eligible": str(final),
                   "target": target_points(final, st["percent"])}
            for k, v in exp.items():
                if str(got[k]) != str(v):
                    problems.append(f"langkah {i}: {k} harap {v}, dapat {got[k]}")
            continue
        if op == "claim":  # §3.5 TD-27: masa klaim dihitung dari tanggal DO
            days = (st["linked_on"] - st["trans_date"]).days
            deadline = st["trans_date"] + datetime.timedelta(days=st["window_days"])
            got = {"days": days, "deadline": deadline, "claimable": st["linked_on"] <= deadline}
            for k, v in st["expect"].items():
                if got[k] != v:
                    problems.append(f"langkah {i}: {k} harap {v}, dapat {got[k]}")
            continue
        if op == "evaluate":
            rows = book.evaluate(st["accrual"], st["target"], st["state"], st.get("owner"))
        elif op == "redeem":
            book.redeem(st["member"], st["points"])
            rows = None
        elif op == "expire":
            book.expire_lots_of(st["member"], st["accrual"])
            rows = None
        else:
            problems.append(f"langkah {i}: op tidak dikenal {op}")
            continue
        exp = st.get("expect", {})
        if "ledger" in exp:
            got = [[r["member"], r["entry"], r["bucket"], r["points"]] for r in rows]
            want = [list(x) for x in exp["ledger"]]
            if got != want:
                problems.append(f"langkah {i} ({op}): ledger\n             harap {want}\n             dapat {got}")
        for who, bal in exp.get("balances", {}).items():
            m = book.member(who)
            got = [m.bal["PENDING"], m.bal["AVAILABLE"], m.bal["DEBT"]]
            if got != bal:
                problems.append(f"langkah {i}: saldo {who} [pending, available, debt] harap {bal}, dapat {got}")
        problems += [f"langkah {i}: {b}" for b in book.check_invariants()]
    return problems


def main():
    here = pathlib.Path(__file__).resolve().parent
    scenarios = yaml.safe_load((here / "skenario.yaml").read_text(encoding="utf-8"))["scenarios"]
    failed = 0
    for sc in scenarios:
        problems = run(sc)
        failed += bool(problems)
        print(f"[{'LULUS' if not problems else 'GAGAL'}] {sc['id']} {sc['title']}")
        for p in problems:
            print(f"         - {p}")
    print(f"\n{len(scenarios) - failed} dari {len(scenarios)} skenario lulus.")
    sys.exit(1 if failed else 0)


if __name__ == "__main__":
    main()
