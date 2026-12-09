// Menyalin aset design system yang disetujui (folder design/) ke aplikasi admin. Satu sumber kebenaran:
// file di design/ diubah lewat persetujuan desain, lalu disalin ke sini. `--check` dipakai CI untuk memastikan
// salinan tidak diubah langsung di admin/.
import { readFileSync, writeFileSync, existsSync, mkdirSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const root = join(here, "..");
const design = join(root, "..", "design");
const check = process.argv.includes("--check");

// Akhir baris disamakan (LF) agar hasil sama di checkout Windows maupun Linux.
const lf = (buf) => Buffer.from(buf.toString("utf8").replace(/\r\n/g, "\n"));

function sprite() {
  const js = readFileSync(join(design, "egafood-icons.js"), "utf8").replace(/\r\n/g, "\n");
  const m = js.match(/`([\s\S]*)`/);
  if (!m) throw new Error("egafood-icons.js: sprite SVG tidak ditemukan");
  const inner = m[1].trim().match(/^<svg[^>]*>([\s\S]*)<\/svg>$/);
  if (!inner) throw new Error("egafood-icons.js: format sprite berubah");
  // Isi sprite disalin apa adanya (konten desain statis yang sudah disetujui, bukan input pengguna).
  return (
    "// DIBUAT OTOMATIS oleh scripts/sync-design.mjs dari design/egafood-icons.js. Jangan diubah langsung.\n" +
    `const SPRITE = ${JSON.stringify(inner[1])};\n\n` +
    "export function IconSprite() {\n" +
    '  return <svg width="0" height="0" style={{ position: "absolute" }} aria-hidden="true" dangerouslySetInnerHTML={{ __html: SPRITE }} />;\n' +
    "}\n"
  );
}

const outputs = [
  ["src/styles/egafood-ui.css", lf(readFileSync(join(design, "egafood-ui.css")))],
  ["src/styles/egafood-admin.css", lf(readFileSync(join(design, "egafood-admin.css")))],
  // Design system v2 (dokumen 47, RD-1–RD-5): lapisan token dan komponen dasar di atas dua file di atas.
  ["src/styles/egafood-v2.css", lf(readFileSync(join(design, "egafood-v2.css")))],
  ["src/components/IconSprite.tsx", Buffer.from(sprite())],
  ["public/egafood-logo.webp", readFileSync(join(design, "assets", "egafood-logo.webp"))],
  ["public/egavaganza-mark.svg", lf(readFileSync(join(design, "assets", "egavaganza-mark.svg")))],
];

const stale = [];
for (const [rel, content] of outputs) {
  const dst = join(root, rel);
  const same = existsSync(dst) && Buffer.compare(readFileSync(dst), content) === 0;
  if (check) {
    if (!same) stale.push(rel);
    continue;
  }
  if (!same) {
    mkdirSync(dirname(dst), { recursive: true });
    writeFileSync(dst, content);
    console.log("disalin:", rel);
  }
}
if (check && stale.length) {
  console.error("Salinan design system tidak sama dengan design/ (jalankan npm run sync:design):\n  " + stale.join("\n  "));
  process.exit(1);
}
