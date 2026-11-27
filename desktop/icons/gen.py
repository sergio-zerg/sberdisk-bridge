# Icons of sberdisk-tray. Run from desktop/icons: uv run --with pillow gen.py
#
# Original icon: a folder with a cloud cut out of it (the disk as a folder),
# chosen by the owner on 28.11.2026. Drawn at 8x and downsampled. Not
# SberBank's logo or colors. "-off" icons are the same at 38 % opacity: the
# disk is not mounted (macOS draws a translucent template icon grey).
from PIL import Image, ImageDraw

SS = 8
OFF = 0.38


def cloud(d, x, y, w, fill):
    def c(cx, cy, r):
        d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=fill)

    c(x + w * 0.28, y + w * 0.40, w * 0.19)
    c(x + w * 0.52, y + w * 0.28, w * 0.25)
    c(x + w * 0.75, y + w * 0.42, w * 0.18)
    d.rounded_rectangle([x, y + w * 0.36, x + w, y + w * 0.62], radius=w * 0.13, fill=fill)


def glyph(size, color, alpha=1.0, pad=0.06):
    S = size * SS
    im = Image.new("L", (S, S), 0)
    d = ImageDraw.Draw(im)
    p = S * pad
    w = S - 2 * p
    d.rounded_rectangle([p, p + w * 0.12, p + w * 0.45, p + w * 0.30], radius=w * 0.06, fill=255)  # tab
    d.rounded_rectangle([p, p + w * 0.22, p + w, p + w * 0.88], radius=w * 0.10, fill=255)  # folder
    cloud(d, p + w * 0.22, p + w * 0.36, w * 0.56, fill=0)  # cloud cut out
    mask = im.resize((size, size), Image.LANCZOS)
    if alpha < 1:
        mask = mask.point(lambda v: int(v * alpha))
    out = Image.new("RGBA", (size, size), color + (0,))
    out.putalpha(mask)
    return out


def app_icon(size, bg_top, bg_bot, fg):
    S = size
    bg = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    grad = Image.new("RGBA", (S, S))
    for y in range(S):
        t = y / (S - 1)
        c = tuple(int(bg_top[i] * (1 - t) + bg_bot[i] * t) for i in range(3)) + (255,)
        ImageDraw.Draw(grad).line([(0, y), (S, y)], fill=c)
    m = Image.new("L", (S, S), 0)
    ImageDraw.Draw(m).rounded_rectangle([S * 0.1, S * 0.1, S * 0.9, S * 0.9], radius=S * 0.18, fill=255)
    bg.paste(grad, (0, 0), m)
    g = glyph(int(S * 0.60), fg, pad=0.02)
    bg.alpha_composite(g, (int(S * 0.20), int(S * 0.19)))
    return bg


if __name__ == "__main__":
    black, ink, paper = (0, 0, 0), (32, 34, 40), (240, 242, 246)
    glyph(44, black).save("tray-template.png")  # macOS menu bar, mounted
    glyph(44, black, OFF).save("tray-template-off.png")  # not mounted
    glyph(64, ink).save("tray-light.png")  # light taskbars (Windows, Linux)
    glyph(64, ink, OFF).save("tray-light-off.png")
    glyph(64, paper).save("tray-dark.png")  # dark taskbars
    glyph(64, paper, OFF).save("tray-dark-off.png")
    app_icon(1024, (250, 251, 255), (226, 232, 250), (58, 76, 200)).save("app-light.png")
    app_icon(1024, (44, 48, 66), (20, 22, 32), (150, 170, 255)).save("app-dark.png")
