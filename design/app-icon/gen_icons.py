"""Ikon aplikasi "Koin Poin" (pengganti "Jagung Poin"; tanpa unsur jagung).

Satu sumber bentuk -> SVG induk di design/app-icon/ -> PNG untuk Android, web aplikasi member, dan admin.
PNG dirender oleh Chrome/Edge headless yang sudah terpasang, lalu diperkecil dengan Pillow.
Jalankan dari akar repo:  python -I design/app-icon/gen_icons.py
"""
import os
import shutil
import subprocess
import sys
import tempfile

from PIL import Image

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
OUT = os.path.join(ROOT, "design", "app-icon")

BG = "#3A160A"      # --br-900
GOLD = "#FFD27A"    # --corn-300 (kuning)
COIN = "#E77C16"    # --or-500

SPARK = "M0 -1C.11 -.3 .3 -.11 1 0C.3 .11 .11 .3 0 1C-.11 .3 -.3 .11 -1 0C-.3 -.11 -.11 -.3 0 -1Z"
STAR = ("M256 184L274.81 236.11L330.18 237.9L286.43 271.89L301.85 325.1L256 294L210.15 325.1"
        "L225.57 271.89L181.82 237.9L237.19 236.11Z")


def art(mono=None):
    """Isi ikon pada kanvas 512 (tanpa latar): koin poin berbintang + percikan. mono = siluet satu warna."""
    if mono:
        return (f'<circle cx="256" cy="262" r="136" fill="none" stroke="{mono}" stroke-width="30"/>'
                f'<path d="{STAR}" fill="{mono}"/>'
                f'<path d="{SPARK}" transform="translate(398 120) scale(44)" fill="{mono}"/>')
    return (f'<circle cx="256" cy="262" r="150" fill="{COIN}"/>'
            f'<circle cx="256" cy="262" r="118" fill="none" stroke="{GOLD}" stroke-width="10" opacity=".9"/>'
            f'<path d="{STAR}" fill="{GOLD}"/>'
            f'<path d="{SPARK}" transform="translate(398 120) scale(44)" fill="{GOLD}"/>'
            f'<path d="{SPARK}" transform="translate(440 190) scale(16)" fill="{GOLD}" opacity=".8"/>')


def svg(body):
    return f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512">{body}</svg>\n'


def scaled(body, s):
    return f'<g transform="translate(256 256) scale({s}) translate(-256 -256)">{body}</g>'


MASTERS = {
    # Ikon utama: kotak sudut membulat (web "any", admin, Android lama)
    "app-icon.svg": svg(f'<rect width="512" height="512" rx="112" fill="{BG}"/>' + art()),
    # Penuh tanpa sudut (maskable web): isi diperkecil ke zona aman 80%
    "app-icon-full.svg": svg(f'<rect width="512" height="512" fill="{BG}"/>' + scaled(art(), 0.84)),
    # Lapisan depan ikon adaptif Android (108 dp, zona aman 66 dp)
    "app-icon-foreground.svg": svg(scaled(art(), 0.62)),
    # Lapisan monokrom Android 13+ dan ikon notifikasi (siluet putih)
    "app-icon-monochrome.svg": svg(scaled(art("#FFFFFF"), 0.62)),
    "app-icon-notification.svg": svg(scaled(art("#FFFFFF"), 0.92)),
}


def browser():
    for p in [r"C:\Program Files\Google\Chrome\Application\chrome.exe",
              r"C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe",
              shutil.which("chrome") or "", shutil.which("msedge") or ""]:
        if p and os.path.exists(p):
            return p
    sys.exit("Chrome/Edge tidak ditemukan")


def render(svg_text, px, tmp):
    html = os.path.join(tmp, "r.html")
    png = os.path.join(tmp, "r.png")
    with open(html, "w", encoding="utf-8") as f:
        f.write('<!doctype html><html><body style="margin:0;background:transparent;overflow:hidden">'
                + svg_text.replace("<svg ", f'<svg width="{px}" height="{px}" style="display:block" ', 1)
                + "</body></html>")
    if os.path.exists(png):
        os.remove(png)
    subprocess.run([browser(), "--headless=new", "--disable-gpu", "--hide-scrollbars",
                    "--default-background-color=00000000", f"--window-size={px},{px}",
                    f"--screenshot={png}", "file:///" + html.replace("\\", "/")],
                   check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    return Image.open(png).convert("RGBA").crop((0, 0, px, px)).copy()


def save(img, rel, size):
    path = os.path.join(ROOT, rel)
    os.makedirs(os.path.dirname(path), exist_ok=True)
    img.resize((size, size), Image.LANCZOS).save(path, optimize=True)
    print("ditulis:", rel)


def main():
    for name, text in MASTERS.items():
        with open(os.path.join(OUT, name), "w", encoding="utf-8", newline="\n") as f:
            f.write(text)
    with tempfile.TemporaryDirectory() as tmp:
        big = {n: render(t, 1024, tmp) for n, t in MASTERS.items()}
    res = "mobile/android/app/src/main/res"
    dens = {"mdpi": 1, "hdpi": 1.5, "xhdpi": 2, "xxhdpi": 3, "xxxhdpi": 4}
    for d, k in dens.items():
        save(big["app-icon.svg"], f"{res}/mipmap-{d}/ic_launcher.png", round(48 * k))
        save(big["app-icon-foreground.svg"], f"{res}/mipmap-{d}/ic_launcher_foreground.png", round(108 * k))
        save(big["app-icon-monochrome.svg"], f"{res}/mipmap-{d}/ic_launcher_monochrome.png", round(108 * k))
        save(big["app-icon-notification.svg"], f"{res}/drawable-{d}/ic_stat_notify.png", round(24 * k))
    save(big["app-icon.svg"], "mobile/web/favicon.png", 32)
    save(big["app-icon.svg"], "mobile/web/icons/Icon-192.png", 192)
    save(big["app-icon.svg"], "mobile/web/icons/Icon-512.png", 512)
    save(big["app-icon-full.svg"], "mobile/web/icons/Icon-maskable-192.png", 192)
    save(big["app-icon-full.svg"], "mobile/web/icons/Icon-maskable-512.png", 512)
    save(big["app-icon-full.svg"], "admin/src/app/apple-icon.png", 180)
    shutil.copyfile(os.path.join(OUT, "app-icon.svg"), os.path.join(ROOT, "admin/src/app/icon.svg"))
    print("ditulis: admin/src/app/icon.svg")


if __name__ == "__main__":
    main()
