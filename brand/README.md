# Langshoot

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="readme-hero-dark.png">
  <img src="readme-hero.png" alt="Langshoot Reading Shoot card showing 踏襲, とうしゅう, toushuu" width="800">
</picture>

## Mark and type

The 64-unit tile has a 15-unit corner radius. The open rim frames a single dot, with a tapered 45° sightline through the gap. The target sits slightly left and low to balance the tip. The favicon enlarges the dot for small screens and reverses the ink and paper colors with the browser’s color scheme.

The name is **Langshoot**. The serif letters are outlined paths in every lockup. Use [logo.svg](logo.svg) on light surfaces, [logo-inverse.svg](logo-inverse.svg) on dark surfaces and [logo-stacked.svg](logo-stacked.svg) for a centered vertical arrangement. The standalone marks use `#0c0c0c` and `#ffffff`. Chinese copy and the Japanese practice prompt appear only in the promotional illustrations.

## Build

Run from the repository root. The tested versions use Python 3.12.

```sh
python -m pip install fonttools==4.55.3 pillow==11.0.0 resvg-py==0.6.0
python scripts/build_brand.py
python scripts/validate_brand.py
```

The first build fetches four font files from GitHub into the ignored `.cache/` and checks their SHA-256 hashes. Later builds can run offline. The generator uses fontTools for outlines, resvg for SVG rasterization and Pillow for supersampled banners and icons. It syncs the adaptive SVG favicon, 16/32/48 ICO, square Apple touch icon, two PNG icons and normal mark to [web/public](../web/public/). The verifier checks XML, geometry, raster dimensions, icon layers and byte equality of deployed copies.

## Artwork and fonts

The original artwork and generator follow the project [MIT license](../LICENSE). The generator uses Noto Serif CJK JP SemiBold for the name and Japanese, Noto Serif CJK SC Bold for the headline, Noto Sans CJK SC Medium for interface copy and IBM Plex Mono Medium for Latin labels. These fonts are licensed under SIL OFL 1.1. See the [Noto Serif](https://github.com/notofonts/noto-cjk/blob/Serif2.003/Serif/LICENSE), [Noto Sans](https://github.com/notofonts/noto-cjk/blob/Sans2.004/LICENSE) and [IBM Plex](https://github.com/IBM/plex/blob/v6.4.0/LICENSE.txt) notices. The exported graphics contain artwork only. Font files remain in the local build cache and retain their original licenses.
