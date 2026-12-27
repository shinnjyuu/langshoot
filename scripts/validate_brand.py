"""Check exported dimensions, vector primitives and the deployed public copies."""
from xml.etree import ElementTree

from PIL import Image

from build_brand import OUT, PUBLIC, SYNC, raster


def check(condition, name):
    if not condition:
        raise ValueError(name)


def main():
    expected = {"logo", "logo-inverse", "logo-stacked", "logo-mark", "logo-mark-inverse", "favicon"}
    files = list(OUT.glob("*.svg"))
    check({p.stem for p in files} == expected, "SVG inventory")
    for path in files:
        xml = path.read_text(encoding="utf-8")
        root = ElementTree.fromstring(xml)
        tags = {node.tag.removeprefix("{http://www.w3.org/2000/svg}") for node in root.iter()}
        allowed = {"svg", "rect", "circle", "path", "g"}
        if path.stem == "favicon":
            allowed.add("style")
            check("@media(prefers-color-scheme:dark)" in xml, path.name)
        check({"svg", "path", "rect", "circle"} <= tags <= allowed, path.name)
        if path.stem.startswith("logo-mark") or path.stem == "favicon":
            check(root.get("viewBox") == "0 0 64 64" and 'rx="15"' in xml, path.name)
        size = tuple(int(root.attrib[k]) for k in ("width", "height"))
        rendered = raster(xml, size[0])
        check(rendered.size == size and rendered.getbbox() is not None, path.name)

    dimensions = {
        "apple-touch-icon.png": (180, 180), "icon-192.png": (192, 192),
        "icon-512.png": (512, 512), "readme-hero.png": (1600, 800),
        "readme-hero-dark.png": (1600, 800), "social-preview.jpg": (1280, 640),
    }
    for name, size in dimensions.items():
        with Image.open(OUT / name) as im:
            im.load()
            check(im.size == size and im.format == ("JPEG" if name.endswith(".jpg") else "PNG"), name)
    with Image.open(OUT / "favicon.ico") as im:
        check(im.ico.sizes() == {(s, s) for s in (16, 32, 48)}, "ICO inventory")
        for size in im.ico.sizes():
            check(im.ico.getimage(size).size == size, "ICO layer")
    for name in SYNC:
        check((PUBLIC / name).read_bytes() == (OUT / name).read_bytes(), "Public copy of " + name)
    print("Brand OK: 6 geometry SVGs, 5 PNGs, JPEG, ICO (16/32/48), 6 identical public copies")


if __name__ == "__main__":
    main()
