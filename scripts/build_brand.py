"""Build Langshoot geometry, raster previews and the public icon set."""
import io
import math
import shutil
from pathlib import Path

import resvg_py
from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen
from fontTools.ttLib import TTFont
from PIL import Image, ImageDraw, ImageFilter, ImageFont

from sources import ROOT, fetch

OUT = ROOT / "brand"
PUBLIC = ROOT / "web" / "public"
SYNC = ("logo-mark.svg", "favicon.svg", "favicon.ico", "apple-touch-icon.png",
        "icon-192.png", "icon-512.png")
INK, WHITE = "#0c0c0c", "#ffffff"
FACES = {
    "jp": ("notofonts/noto-cjk/Serif2.003/Serif/OTF/Japanese/NotoSerifCJKjp-SemiBold.otf",
           "14618550f2b4c1696b82c1a7bb7735102195bdbe00bad0b0f0aa8e6c8d8e020c"),
    "cn": ("notofonts/noto-cjk/Serif2.003/Serif/OTF/SimplifiedChinese/NotoSerifCJKsc-Bold.otf",
           "8af07d4b6c2e82bcc72a30e066eaf295f11b9424f4aad2eaa9fe0e9c3b38fc73"),
    "sans": ("notofonts/noto-cjk/Sans2.004/Sans/OTF/SimplifiedChinese/NotoSansCJKsc-Medium.otf",
             "ca094f6b0001fb048ca39ddd797a0cdb0179e1e55c6561e111c49c3e6a61d7b7"),
    "mono": ("IBM/plex/v6.4.0/IBM-Plex-Mono/fonts/complete/ttf/IBMPlexMono-Medium.ttf",
             "0bede3debdea8488bbb927f8f0650d915073209734a67fe8cd5a3320b572511c"),
}

# Target centered slightly low and left to balance the stroke exiting at 45 degrees.
# Two true circular arcs form the rim. The sightline stops short of the dot.
RING = "M36 13 A21 21 0 1 0 51 28 L45 30 A15.23 15.23 0 1 1 34 19 Z"
RAY = "M34.5 26.5 L54 10 L37.5 29.5 Z"


def svg(w, h, body):
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {w} {h}" '
            f'width="{w}" height="{h}" aria-label="Langshoot">{body}</svg>\n')


def mark(inverse=False, adaptive=False):
    bg, fg = (WHITE, INK) if inverse else (INK, WHITE)
    css = ""
    if adaptive:
        css = (f"<style>@media(prefers-color-scheme:dark){{rect{{fill:{WHITE}}}"
               f"path,circle{{fill:{INK}}}}}</style>")
    return (css + f'<rect width="64" height="64" rx="15" fill="{bg}"/>'
            f'<path fill="{fg}" d="{RING} {RAY}"/>'
            f'<circle cx="30.5" cy="33.5" r="{5 if adaptive else 4.6}" fill="{fg}"/>')


def lettering(font, size):
    glyphs, cmap = font.getGlyphSet(), font.getBestCmap()
    scale = size / font["head"].unitsPerEm
    pen = SVGPathPen(glyphs, ntos=lambda x: f"{x:.3f}".rstrip("0").rstrip("."))
    x = 0
    for char in "Langshoot":
        glyph = glyphs[cmap[ord(char)]]
        glyph.draw(TransformPen(pen, (scale, 0, 0, -scale, x, 0)))
        x += glyph.width * scale - size * .035
    return pen.getCommands(), math.ceil(x + size * .035)


def lockup(font, inverse=False, stacked=False):
    d, width = lettering(font, 29 if stacked else 47)
    w = width + (6 if stacked else 83)
    x, baseline = (3, 102) if stacked else (81, 46)
    tile = mark(inverse)
    if stacked:
        tile = f'<g transform="translate({(w - 64) / 2:g} 0)">{tile}</g>'
    return svg(w, 114 if stacked else 64,
               tile + f'<path transform="translate({x} {baseline})" fill="{WHITE if inverse else INK}" d="{d}"/>')


def raster(xml, width):
    raw = resvg_py.svg_to_bytes(svg_string=xml, width=width, skip_system_fonts=True)
    with Image.open(io.BytesIO(raw)) as im:
        return im.convert("RGBA")


def icons(font):
    files = {
        "logo-mark.svg": svg(64, 64, mark()),
        "logo-mark-inverse.svg": svg(64, 64, mark(True)),
        "favicon.svg": svg(64, 64, mark(adaptive=True)),
        "logo.svg": lockup(font),
        "logo-inverse.svg": lockup(font, inverse=True),
        "logo-stacked.svg": lockup(font, stacked=True),
    }
    for name, xml in files.items():
        (OUT / name).write_text(xml, encoding="utf-8", newline="\n")
    master = raster(files["logo-mark.svg"], 2048)
    for size in (180, 192, 512):
        icon = master.resize((size, size), Image.Resampling.LANCZOS)
        if size == 180:
            # Let the OS supply its own corner mask.
            square = Image.new("RGB", icon.size, INK)
            square.paste(icon, mask=icon)
            square.save(OUT / "apple-touch-icon.png")
        else:
            icon.save(OUT / f"icon-{size}.png")
    raster(files["favicon.svg"], 512).save(OUT / "favicon.ico", sizes=[(s, s) for s in (16, 32, 48)])
    return files


def hero(faces, logo, dark):
    scale = 3
    width, height = 1600, 800
    fg, muted, line, grid, card = (("#fafafa", "#b8b8b8", "#464646", "#2d2d2d", "#1c1c1c")
                                  if dark else (INK, "#666666", "#d3d3d3", "#dcdcdc", WHITE))
    start, end = (11, 20) if dark else (244, 234)
    # One diagonal gradient shared by the two editions.
    strip = Image.new("L", (width, height))
    strip.putdata([round(start + (end - start) * (x + y) / (width + height - 2))
                   for y in range(height) for x in range(width)])
    im = strip.resize((width * scale, height * scale)).convert("RGB")
    draw = ImageDraw.Draw(im)

    def coords(*args):
        return tuple(round(n * scale) for n in args)

    def text(x, y, s, size, face="mono", color=fg, anchor="lm"):
        font = ImageFont.truetype(str(faces[face]), round(size * scale))
        draw.text(coords(x, y), s, color, font=font, anchor=anchor)

    def rule(x1, y1, x2, y2, color=line, weight=1):
        draw.line(coords(x1, y1, x2, y2), color, round(weight * scale))

    def box(x, y, w, h, r, fill=None, edge=None):
        draw.rounded_rectangle(coords(x, y, x + w, y + h), r * scale,
                               fill=fill, outline=edge, width=scale)

    # Sight calibration marks behind the card stay clear of the headline.
    cx, cy = 1152, 400
    for radius in (414, 493):
        draw.ellipse(coords(cx-radius, cy-radius, cx+radius, cy+radius), outline=grid, width=scale)
    for i in range(144):
        angle = i * math.pi / 72
        dx, dy = math.cos(angle), math.sin(angle)
        outer = 461 if i % 6 == 0 else 449
        rule(cx + 442*dx, cy + 442*dy, cx + outer*dx, cy + outer*dy, grid, 1.5)

    wordmark = raster(logo, round(56 * scale * logo_width(logo) / 64))
    im.paste(wordmark, coords(100, 84), wordmark)
    for i, part in enumerate(("识字，", "盲打，", "即斩。")):
        text(94 + 48*i, 248 + 105*i, part, 99, "cn")
    text(100, 575, "快节奏多语种练习与弱点狙击平台", 27, "sans", muted)
    x = 100
    for label, w in (("JLPT N1", 122), ("Go + React", 156), ("Self-Hosted", 169)):
        box(x, 676, w, 46, 23, edge="#505050" if dark else "#c9c9c9")
        text(x+w/2, 699, label, 17, color="#dedede" if dark else "#393939", anchor="mm")
        x += w + 14

    bounds = (838, 91, 1466, 709)
    for offset, blur, opacity in ((26, 36, 75 if dark else 28), (4, 6, 48 if dark else 10)):
        mask = Image.new("L", im.size)
        a, b, c, d = bounds
        ImageDraw.Draw(mask).rounded_rectangle(coords(a, b+offset, c, d+offset), 34*scale, opacity)
        im.paste((0, 0, 0), mask=mask.filter(ImageFilter.GaussianBlur(blur*scale)))
    box(838, 91, 628, 618, 34, card, "#393939" if dark else "#e5e5e5")
    box(881, 132, 44, 31, 8, fg)
    text(903, 147, "01", 17, color=card, anchor="mm")
    text(943, 147, "READING SHOOT", 20)
    text(1355, 147, "18 / 20", 17, color=muted, anchor="rm")
    ring = coords(1380, 126, 1422, 168)
    draw.ellipse(ring, outline=line, width=4*scale)
    draw.arc(ring, -90, 234, fill=fg, width=4*scale)
    rule(881, 203, 1423, 203)
    text(cx, 332, "踏襲", 146, "jp", anchor="mm")
    text(cx, 471, "とうしゅう", 42, "jp", anchor="mm")
    text(cx, 527, "toushuu", 23, color=muted, anchor="mm")
    rule(881, 592, 1423, 592)
    box(881, 626, 258, 48, 24, fg)
    rule(903, 650, 909, 656, card, 2.5)
    rule(909, 656, 920, 643, card, 2.5)
    text(934, 649, "MASTERED", 17, color=card)
    draw.ellipse(coords(1029, 648, 1033, 652), fill=card)
    text(1045, 649, "一击即斩", 17, "sans", card)
    text(1423, 650, "0.86 s", 20, color=muted, anchor="rm")
    return im.resize((width, height), Image.Resampling.LANCZOS)


def logo_width(xml):
    from xml.etree.ElementTree import fromstring
    return int(fromstring(xml).attrib["width"])


def main():
    OUT.mkdir(exist_ok=True)
    PUBLIC.mkdir(parents=True, exist_ok=True)
    faces = {key: fetch(Path(path).name, path, digest) for key, (path, digest) in FACES.items()}
    with TTFont(faces["jp"]) as font:
        files = icons(font)
    for dark in (False, True):
        image = hero(faces, files["logo-inverse.svg" if dark else "logo.svg"], dark)
        image.save(OUT / ("readme-hero-dark.png" if dark else "readme-hero.png"))
        if not dark:
            image.resize((1280, 640), Image.Resampling.LANCZOS).save(
                OUT / "social-preview.jpg", quality=95, subsampling=0)
    for name in SYNC:
        shutil.copyfile(OUT / name, PUBLIC / name)
    print(f"Built {OUT.name}/ and synced {len(SYNC)} assets to web/public/")


if __name__ == "__main__":
    main()
