# Icons of sberdisk-tray. Run from desktop/icons: uv run --with pillow gen.py
#
# Original icon for sberdisk-bridge: a cloud whose base is an arch (a bridge
# to the cloud). Drawn at 8x and downsampled. Not SberBank's colors or logo.
from PIL import Image, ImageDraw


def glyph(size, color, pad=0.02):
    S = size * 8
    im = Image.new("L", (S, S), 0)
    d = ImageDraw.Draw(im)
    p = S * pad
    w = S - 2 * p

    def circ(cx, cy, r):
        d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=255)

    # a wide cloud
    top, bot = p + w * 0.50, p + w * 0.80
    circ(p + w * 0.27, p + w * 0.55, w * 0.18)
    circ(p + w * 0.50, p + w * 0.42, w * 0.25)
    circ(p + w * 0.73, p + w * 0.54, w * 0.19)
    d.rounded_rectangle([p, top, p + w, bot], radius=(bot - top) / 2, fill=255)
    # an arch cut into its base: the bridge
    ar = w * 0.15
    cx = p + w * 0.50
    d.ellipse([cx - ar, bot - ar * 0.95 - ar, cx + ar, bot - ar * 0.95 + ar], fill=0)
    d.rectangle([cx - ar, bot - ar * 0.95, cx + ar, S], fill=0)
    mask = im.resize((size, size), Image.LANCZOS)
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
    g = glyph(int(S * 0.64), fg, pad=0.02)
    bg.alpha_composite(g, (int(S * 0.18), int(S * 0.20)))
    return bg


if __name__ == "__main__":
    glyph(44, (0, 0, 0)).save("tray-template.png")  # macOS menu bar template: black + alpha
    glyph(64, (32, 34, 40)).save("tray-light.png")  # light taskbars (Windows, Linux)
    glyph(64, (240, 242, 246)).save("tray-dark.png")  # dark taskbars
    app_icon(1024, (250, 251, 255), (226, 232, 250), (58, 76, 200)).save("app-light.png")
    app_icon(1024, (44, 48, 66), (20, 22, 32), (150, 170, 255)).save("app-dark.png")
