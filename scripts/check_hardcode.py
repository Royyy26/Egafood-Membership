#!/usr/bin/env python3
"""Pemeriksaan "tanpa hardcode" di CI (dokumen 17 §7).

Menolak kode produksi yang memuat nama perusahaan contoh, Database ID contoh, atau persentase sebagai literal.
Folder uji dan data contoh dikecualikan. Baris yang memang perlu bisa diberi komentar `hardcode-ok: <alasan>`.
"""
import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parents[1]
SCAN = [("backend", (".go", ".sql")), ("admin/src", (".ts", ".tsx"))]
SKIP_PARTS = {"test", "testdata", "fixtures", "node_modules", ".next"}
PERCENT = re.compile(r"""(?<![\w.])\d+(?:[.,]\d+)?\s?%""")


def skipped(p: pathlib.Path) -> bool:
    return bool(SKIP_PARTS.intersection(p.parts)) or p.name.endswith(("_test.go", ".test.ts", ".test.tsx"))


def main() -> int:
    deny = [l.strip() for l in (ROOT / "scripts" / "hardcode-denylist.txt").read_text(encoding="utf-8").splitlines()
            if l.strip() and not l.startswith("#")]
    deny_re = [(d, re.compile(r"(?<![\w])" + re.escape(d) + r"(?![\w])", re.I)) for d in deny]
    problems = []
    for base, exts in SCAN:
        root = ROOT / base
        if not root.exists():
            continue
        for p in sorted(root.rglob("*")):
            if not p.is_file() or p.suffix not in exts or skipped(p.relative_to(ROOT)):
                continue
            for no, line in enumerate(p.read_text(encoding="utf-8").splitlines(), 1):
                if "hardcode-ok:" in line:
                    continue
                rel = p.relative_to(ROOT).as_posix()
                for d, rx in deny_re:
                    if rx.search(line):
                        problems.append(f"{rel}:{no}: data contoh '{d}'")
                # Komentar SQL boleh menjelaskan satuan (mis. "10.0000 = 10%"); nilai di kode tidak.
                code = line.split("--", 1)[0] if p.suffix == ".sql" else line
                m = PERCENT.search(code)
                if m:
                    problems.append(f"{rel}:{no}: literal persentase '{m.group(0)}'")
    for x in problems:
        print(x)
    print(f"pemeriksaan hardcode: {len(problems)} temuan")
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main())
