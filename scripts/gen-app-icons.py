#!/usr/bin/env python3
"""Generate cross-platform Workbench app icons (PNG / ICO / ICNS).

Cute figurative mascot: smiling notebook + pencil on soft blue tile.
Source vector: apps/shell/assets/icon.svg (also copied to web favicon).
"""
from __future__ import annotations

import subprocess
from pathlib import Path

from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parents[1]
ASSETS = ROOT / "apps" / "shell" / "assets"
WEB_PUBLIC = ROOT / "web" / "public"
SIZES = (16, 32, 48, 64, 128, 256, 512, 1024)


def lerp(a: float, b: float, t: float) -> float:
    return a + (b - a) * t


def draw_icon(size: int) -> Image.Image:
    s = float(size)
    pad = s * 0.055
    x0, y0 = pad, pad
    x1, y1 = s - pad, s - pad
    radius = (x1 - x0) * 0.23

    # Build rounded blue gradient tile via mask
    tile = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    td = ImageDraw.Draw(tile)
    bands = max(12, size // 8)
    for i in range(bands):
        t = i / max(1, bands - 1)
        yy0 = y0 + (y1 - y0) * (i / bands)
        yy1 = y0 + (y1 - y0) * ((i + 1) / bands) + 1
        color = (
            int(lerp(110, 27, t)),
            int(lerp(200, 122, t)),
            int(lerp(255, 232, t)),
            255,
        )
        td.rectangle([x0, yy0, x1, yy1], fill=color)

    mask = Image.new("L", (size, size), 0)
    ImageDraw.Draw(mask).rounded_rectangle([x0, y0, x1, y1], radius=radius, fill=255)
    img = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    img.paste(tile, (0, 0), mask)
    d = ImageDraw.Draw(img)

    # Top gloss
    gloss = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    gd = ImageDraw.Draw(gloss)
    gd.ellipse(
        [x0 - s * 0.1, y0 - s * 0.35, x1 + s * 0.05, y0 + (y1 - y0) * 0.72],
        fill=(255, 255, 255, 38),
    )
    gloss.putalpha(
        Image.composite(
            gloss.split()[3],
            Image.new("L", (size, size), 0),
            mask,
        )
    )
    img = Image.alpha_composite(img, gloss)
    d = ImageDraw.Draw(img)

    # Notebook page
    p0 = x0 + (x1 - x0) * 0.20
    p1 = x1 - (x1 - x0) * 0.22
    py0 = y0 + (y1 - y0) * 0.18
    py1 = y1 - (y1 - y0) * 0.16
    pr = max(2, (x1 - x0) * 0.085)
    d.rounded_rectangle([p0, py0, p1, py1], radius=pr, fill=(255, 255, 255, 250))

    # Soft page shadow edge
    d.rounded_rectangle(
        [p0 + (p1 - p0) * 0.92, py0 + 2, p1 + 2, py1 - 2],
        radius=max(1, pr * 0.4),
        fill=(230, 242, 255, 120),
    )

    # Spiral binding dots
    spiral_x = p0 + (p1 - p0) * 0.12
    for i in range(5):
        cy = py0 + (py1 - py0) * (0.16 + i * 0.16)
        rr = max(1.5, s * 0.018)
        d.ellipse([spiral_x - rr, cy - rr, spiral_x + rr, cy + rr], fill=(126, 200, 255, 255))

    # Lined paper
    line_x0 = p0 + (p1 - p0) * 0.28
    for i, w in enumerate((0.72, 0.62, 0.68)):
        ly = py0 + (py1 - py0) * (0.22 + i * 0.10)
        lh = max(1.5, s * 0.018)
        d.rounded_rectangle(
            [line_x0, ly, line_x0 + (p1 - p0) * w, ly + lh],
            radius=lh / 2,
            fill=(201, 228, 255, 255),
        )

    # Face: eyes
    eye_y = py0 + (py1 - py0) * 0.62
    eye_r = max(2.0, s * 0.022)
    for ex in (0.38, 0.62):
        cx = p0 + (p1 - p0) * ex
        d.ellipse(
            [cx - eye_r, eye_y - eye_r, cx + eye_r, eye_y + eye_r],
            fill=(42, 58, 78, 255),
        )
        hr = max(1.0, eye_r * 0.35)
        hx = cx - eye_r * 0.35
        hy = eye_y - eye_r * 0.45
        d.ellipse([hx, hy, hx + hr * 2, hy + hr * 2], fill=(255, 255, 255, 255))

    # Blush cheeks
    cheek_r = max(1.5, s * 0.024)
    for ex in (0.28, 0.72):
        cx = p0 + (p1 - p0) * ex
        cy = eye_y + (py1 - py0) * 0.08
        d.ellipse(
            [cx - cheek_r, cy - cheek_r * 0.75, cx + cheek_r, cy + cheek_r * 0.75],
            fill=(255, 160, 190, 190),
        )

    # Smile arc
    smile = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    sd = ImageDraw.Draw(smile)
    sx0 = p0 + (p1 - p0) * 0.36
    sx1 = p0 + (p1 - p0) * 0.64
    sy0 = eye_y + (py1 - py0) * 0.04
    sy1 = eye_y + (py1 - py0) * 0.22
    sw = max(2, int(round(s * 0.02)))
    sd.arc([sx0, sy0, sx1, sy1], 25, 155, fill=(42, 58, 78, 255), width=sw)
    img = Image.alpha_composite(img, smile)
    d = ImageDraw.Draw(img)

    # Tiny pencil (bottom-right), skip at very small sizes
    if size >= 48:
        pw = max(3.0, s * 0.038)
        ph = max(12.0, s * 0.15)
        px = p1 - pw * 0.4
        py = py1 - ph * 0.85
        pencil = Image.new("RGBA", (size, size), (0, 0, 0, 0))
        pd = ImageDraw.Draw(pencil)
        pd.rounded_rectangle([px, py, px + pw, py + ph], radius=pw / 2, fill=(255, 213, 106, 255))
        pd.rounded_rectangle([px, py, px + pw, py + ph * 0.22], radius=pw / 2, fill=(255, 143, 163, 255))
        tip_y = py + ph
        pd.polygon(
            [
                (px, tip_y - ph * 0.06),
                (px + pw / 2, tip_y + ph * 0.2),
                (px + pw, tip_y - ph * 0.06),
            ],
            fill=(244, 194, 122, 255),
        )
        pd.polygon(
            [
                (px + pw * 0.32, tip_y + ph * 0.06),
                (px + pw / 2, tip_y + ph * 0.2),
                (px + pw * 0.68, tip_y + ph * 0.06),
            ],
            fill=(42, 58, 78, 255),
        )
        pencil = pencil.rotate(28, resample=Image.Resampling.BICUBIC, center=(px + pw / 2, py + ph / 2))
        img = Image.alpha_composite(img, pencil)
        d = ImageDraw.Draw(img)

    # Sparkles
    if size >= 32:
        for cx, cy, rr, col in (
            (x0 + (x1 - x0) * 0.16, y0 + (y1 - y0) * 0.24, s * 0.018, (255, 255, 255, 230)),
            (x1 - (x1 - x0) * 0.16, y0 + (y1 - y0) * 0.20, s * 0.015, (255, 224, 138, 240)),
            (x1 - (x1 - x0) * 0.12, y0 + (y1 - y0) * 0.38, s * 0.011, (255, 255, 255, 190)),
        ):
            d.ellipse([cx - rr, cy - rr, cx + rr, cy + rr], fill=col)

    return img


def main() -> None:
    ASSETS.mkdir(parents=True, exist_ok=True)
    WEB_PUBLIC.mkdir(parents=True, exist_ok=True)

    images: dict[int, Image.Image] = {sz: draw_icon(sz) for sz in SIZES}
    for sz, im in images.items():
        im.save(ASSETS / f"icon-{sz}.png", "PNG")
        print(f"wrote icon-{sz}.png")

    images[512].save(ASSETS / "icon.png", "PNG")
    images[256].save(WEB_PUBLIC / "app-icon-192.png", "PNG")
    images[512].save(WEB_PUBLIC / "app-icon-512.png", "PNG")

    svg = ASSETS / "icon.svg"
    if svg.exists():
        (WEB_PUBLIC / "favicon.svg").write_bytes(svg.read_bytes())
        static = ROOT / "server" / "static"
        if static.is_dir():
            (static / "favicon.svg").write_bytes(svg.read_bytes())
            images[256].save(static / "app-icon-192.png", "PNG")
            images[512].save(static / "app-icon-512.png", "PNG")

    ico_imgs = [images[sz] for sz in (16, 32, 48, 64, 128, 256)]
    ico_imgs[-1].save(
        ASSETS / "icon.ico",
        format="ICO",
        sizes=[(im.width, im.height) for im in ico_imgs],
    )
    print("wrote icon.ico")

    iconset = ASSETS / "icon.iconset"
    if iconset.exists():
        for p in iconset.glob("*"):
            p.unlink()
    else:
        iconset.mkdir()

    mapping = {
        "icon_16x16.png": 16,
        "diana.k@example.org": 32,
        "icon_32x32.png": 32,
        "ivan.p@example.net": 64,
        "icon_128x128.png": 128,
        "wendy.h@example.net": 256,
        "icon_256x256.png": 256,
        "wendy.h@example.net": 512,
        "icon_512x512.png": 512,
        "walt.e@example.net": 1024,
    }
    for name, sz in mapping.items():
        images[sz].save(iconset / name, "PNG")

    try:
        subprocess.run(
            ["iconutil", "-c", "icns", str(iconset), "-o", str(ASSETS / "icon.icns")],
            check=True,
            capture_output=True,
        )
        print("wrote icon.icns")
    except Exception as e:
        print(f"iconutil skipped: {e}")


if __name__ == "__main__":
    main()
