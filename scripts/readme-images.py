"""Composes the README images from the raw captures.

1. go test -tags screenshots -run TestScreenshots ./internal/ui
2. python scripts/readme-images.py

Stills get rounded corners and a soft shadow on a transparent background,
so they sit well on GitHub's light and dark pages. Animations become GIFs.
Raw captures are read from $PC_CLOSER_SHOTS (default: pc-closer-shots in
the system temp directory). Needs Pillow.
"""
import glob
import os
import tempfile

from PIL import Image, ImageDraw, ImageFilter

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
RAW = os.environ.get("PC_CLOSER_SHOTS") or os.path.join(tempfile.gettempdir(), "pc-closer-shots")
OUT = os.path.join(ROOT, "docs", "screenshots")

STILL_SCALE = 2      # matches stillScale in screenshots_test.go
FRAME_SCALE = 1.5    # matches frameScale
FRAME_MS = 50        # 20 frames per second
RADIUS = 8           # window corner radius in points (Windows 11 uses 8)
SHADOW = (15, 23, 42, 92)


def rounded(image: Image.Image, radius: float) -> Image.Image:
    """Clips an image to a rounded rectangle with smooth edges."""
    factor = 4
    w, h = image.size
    mask = Image.new("L", (w * factor, h * factor), 0)
    ImageDraw.Draw(mask).rounded_rectangle((0, 0, w * factor - 1, h * factor - 1), radius * factor, fill=255)
    mask = mask.resize((w, h), Image.LANCZOS)
    out = image.convert("RGBA")
    out.putalpha(mask)
    return out


def with_shadow(window: Image.Image, scale: float, margin: int = 36) -> Image.Image:
    """Places a rounded window on a transparent canvas with a drop shadow."""
    blur = round(22 * scale / 2)
    offset = round(12 * scale / 2)
    pad = round(margin * scale / 2)
    w, h = window.size
    canvas = Image.new("RGBA", (w + 2 * pad, h + 2 * pad), (0, 0, 0, 0))
    shadow = Image.new("RGBA", canvas.size, (0, 0, 0, 0))
    silhouette = Image.new("RGBA", window.size, SHADOW)
    silhouette.putalpha(window.getchannel("A").point(lambda a: a * SHADOW[3] // 255))
    shadow.paste(silhouette, (pad, pad + offset), silhouette)
    shadow = shadow.filter(ImageFilter.GaussianBlur(blur))
    canvas.alpha_composite(shadow)
    canvas.alpha_composite(window, (pad, pad))
    return canvas


def still(name: str, out_name: str | None = None) -> Image.Image:
    image = Image.open(os.path.join(RAW, name + ".png"))
    framed = with_shadow(rounded(image, RADIUS * STILL_SCALE), STILL_SCALE)
    framed.save(os.path.join(OUT, (out_name or name) + ".png"), optimize=True)
    return framed


def hero() -> None:
    """Light scheduling window and dark countdown side by side, widget below."""
    scale = STILL_SCALE
    light = rounded(Image.open(os.path.join(RAW, "light-main.png")), RADIUS * scale)
    dark = rounded(Image.open(os.path.join(RAW, "dark-running.png")), RADIUS * scale)
    widget = rounded(Image.open(os.path.join(RAW, "dark-widget.png")), RADIUS * scale)
    light, dark, widget = (with_shadow(i, scale) for i in (light, dark, widget))
    gap = round(-24 * scale)  # the shadow margins already separate them
    width = light.width + gap + dark.width
    widget_top = light.height - round(52 * scale)
    height = widget_top + widget.height
    canvas = Image.new("RGBA", (width, height), (0, 0, 0, 0))
    canvas.alpha_composite(light, (0, 0))
    canvas.alpha_composite(dark, (light.width + gap, 0))
    canvas.alpha_composite(widget, ((width - widget.width) // 2, widget_top))
    canvas.save(os.path.join(OUT, "hero.png"), optimize=True)


def gif(name: str, width: int | None = None, every: int = 1) -> None:
    """Turns a frame folder into a looping GIF. every=2 keeps every second
    frame, for slow-changing scenes where 10 frames per second is enough."""
    paths = sorted(glob.glob(os.path.join(RAW, name, "*.png")))[::every]
    frames = [Image.open(p).convert("RGB") for p in paths]
    if width:
        height = round(frames[0].height * width / frames[0].width)
        frames = [f.resize((width, height), Image.LANCZOS) for f in frames]
    # Each frame gets its own palette: the colors change a lot between the
    # normal, yellow, red, and gray states, and one shared palette shifts them.
    quantized = [f.quantize(colors=256, method=Image.Quantize.MEDIANCUT, dither=Image.Dither.NONE) for f in frames]
    durations = [FRAME_MS * every] * len(quantized)
    durations[-1] = 1200  # pause on the last frame before looping
    quantized[0].save(os.path.join(OUT, name + ".gif"), save_all=True, append_images=quantized[1:],
                      duration=durations, loop=0, optimize=True, disposal=1)


def main() -> None:
    os.makedirs(OUT, exist_ok=True)
    for old in glob.glob(os.path.join(OUT, "*")):
        os.remove(old)
    for name in ["light-main", "light-clock", "light-running", "light-warning", "light-cancelled", "light-done",
                 "light-settings", "light-about", "light-main-tr", "dark-main", "dark-running", "dark-settings",
                 "dark-clock-12h", "light-widget", "dark-widget", "dark-widget-warning", "dark-widget-critical",
                 "dark-widget-cancelled", "dark-widget-done"]:
        still(name)
    hero()
    gif("anim-start-cancel", width=700)
    gif("anim-finish", width=640, every=2)
    gif("anim-widget-finish", width=525, every=2)
    gif("anim-widget-cancel", width=525)
    for path in sorted(glob.glob(os.path.join(OUT, "*"))):
        print(f"{os.path.getsize(path) // 1024:6d} KB  {os.path.basename(path)}")


if __name__ == "__main__":
    main()
