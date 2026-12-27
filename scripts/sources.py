"""Pinned, checksum-verified inputs. No downloaded files belong in Git."""
import hashlib
from pathlib import Path
from urllib.request import urlopen

ROOT = Path(__file__).resolve().parents[1]
CACHE = ROOT / ".cache"


def fetch(name, path, sha256, *, normalize=False):
    CACHE.mkdir(exist_ok=True)
    target = CACHE / name
    data = target.read_bytes() if target.exists() else None
    if data is None:
        with urlopen("https://raw.githubusercontent.com/" + path, timeout=120) as f:
            data = f.read()
    if normalize:
        data = data.replace(b"\r\n", b"\n")
    if hashlib.sha256(data).hexdigest() != sha256:
        raise ValueError(f"Unexpected digest for {name}. Check upstream or remove {target}")
    if not target.exists():
        target.write_bytes(data)
    return target


INPUTS = {
    "audit_vocab.json": ("wjdartmouth/JLPT/0d1d3410bec90bd4098a7c72de820543cb4f707c/data/json/vocab/n1.json",
                         "09325eb676ec26044e9019afb5ddd460a394a0d8cb51b0b34d30d03124c131ff"),
    "audit_grammar.json": ("wjdartmouth/JLPT/0d1d3410bec90bd4098a7c72de820543cb4f707c/data/json/grammar/n1.json",
                           "b6df1691cf9441f044b18490e25eef02a5c93ad9c0d0d69d62eb889256e6708b"),
    "n1.csv": ("jamsinclair/open-anki-jlpt-decks/1ad66734417aca9dbcca6b2d5ee440cb13ab3ba0/src/n1.csv",
               "c0c9a0ccfb1a0d9a697875f241236b6ae59a1a8cd8d21dbd94a03b66c77d583a"),
    "zh.json": ("lxl66566/Japanese-Chinese-thesaurus/efa75deba396a5cd43d532d8a71dfca961b944af/final.json",
                "c968719eeda1a50ffc70fdb92f360fac042b76b0a336c97c5f2ec74c64cc74cf"),
    "cards.json": ("panda-pig/jlpt-grammar-cards/be96020c693d3a6f949912d69700e877be678ac8/src/data/grammar.json",
                   "3496bcb0c85e2f203816e10e2ec5b42f5c5acc7e260a5bc24e8123bc2135b9a5"),
    "check.json": ("jkindrix/japanese-language-data/04014e06019fc9d4af76e6dbb64ec709fe863c4d/data/grammar/grammar.json",
                   "952c709d1448ba1473e7a1a8baa4c9cd59c2149ed8df804e4b51f85ba2ddc442"),
}


def source(name):
    return fetch(name, *INPUTS[name], normalize=True).read_text(encoding="utf-8-sig")
