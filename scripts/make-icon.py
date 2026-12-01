"""Draws the PC Closer app icon and writes every platform format.

The icon is the badge from the approved design: a rounded square with a
diagonal turquoise-to-blue gradient and a white power symbol. It is drawn
at 8x resolution and scaled down for smooth edges.

Usage: python scripts/make-icon.py   (needs Pillow)
"""
import math
import os

from PIL import Image, ImageDraw

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SIZE = 1024
SUPER = 4  # supersampling factor
START, END = (34, 211, 238), (37, 99, 235)  # #22d3ee -> #2563eb


def badge(size: int) -> Image.Image:
    big = size * SUPER
    # Keep a small transparent margin, as desktop icons usually do.
    margin = round(big * 0.06)
    side = big - 2 * margin
    radius = round(side * 0.32)

    # Diagonal gradient from the top-left to the bottom-right.
    # A linear gradient scales without loss, so draw it small.
    small = 256
    gradient = Image.new("RGBA", (small, small))
    pixels = gradient.load()
    for y in range(small):
        for x in range(small):
            t = (x + y) / (2 * (small - 1))
            pixels[x, y] = tuple(round(a + (b - a) * t) for a, b in zip(START, END)) + (255,)
    gradient = gradient.resize((big, big), Image.BILINEAR)

    mask = Image.new("L", (big, big), 0)
    ImageDraw.Draw(mask).rounded_rectangle((margin, margin, margin + side, margin + side), radius, fill=255)
    icon = Image.new("RGBA", (big, big), (0, 0, 0, 0))
    icon.paste(gradient, (0, 0), mask)

    # Power symbol on the design's 24-unit grid, scaled so the 24 units
    # take 13/22 of the badge, centred.
    unit = side * (13 / 22) / 24
    origin_x = margin + (side - 24 * unit) / 2
    origin_y = margin + (side - 24 * unit) / 2
    point = lambda x, y: (origin_x + x * unit, origin_y + y * unit)
    stroke = 2.6 * unit
    draw = ImageDraw.Draw(icon)

    # Arc "M7 6 a7.75 7.75 0 1 0 10 0": radius 7.75 through (7,6) and (17,6),
    # centre below the chord, drawn around the bottom.
    r = 7.75
    cx, cy = 12, 6 + math.sqrt(r * r - 25)
    start = math.atan2(6 - cy, 17 - cx)
    end = math.atan2(6 - cy, 7 - cx)
    if end < start:
        end += 2 * math.pi
    # Stamp round dots along the centreline: a smooth stroke with round caps.
    half = stroke / 2
    steps = 1400
    for i in range(steps + 1):
        angle = start + (end - start) * i / steps
        px, py = point(cx + r * math.cos(angle), cy + r * math.sin(angle))
        draw.ellipse((px - half, py - half, px + half, py + half), fill="white")
    for i in range(201):
        px, py = point(12, 4 + 8 * i / 200)
        draw.ellipse((px - half, py - half, px + half, py + half), fill="white")
    return icon.resize((size, size), Image.LANCZOS)


def main() -> None:
    master = badge(SIZE)
    icons = os.path.join(ROOT, "packaging", "icons")
    os.makedirs(icons, exist_ok=True)
    master.save(os.path.join(icons, "pc-closer.png"))
    master.save(os.path.join(icons, "pc-closer.ico"),
                sizes=[(16, 16), (20, 20), (24, 24), (32, 32), (40, 40), (48, 48), (64, 64), (128, 128), (256, 256)])
    master.save(os.path.join(icons, "pc-closer.icns"))
    master.resize((256, 256), Image.LANCZOS).save(os.path.join(ROOT, "assets", "app-icon.png"))
    print("wrote", icons, "and assets/app-icon.png")


if __name__ == "__main__":
    main()
