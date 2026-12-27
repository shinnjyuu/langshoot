"""Offline checks for the two UTF-8 release files. Run with Python 3.10+."""
import json
import re
import sys
from collections import Counter

from grammar import GROUPS
from sources import ROOT
from vocab import FOCUS, KANJI, category, romanize, traps

DATA = ROOT / "server" / "data"
VOCAB = "surface reading alt_readings romaji pos category traps"
GRAMMAR = "pattern connection group nuance examples"
REQUIRED = "んがため ずにはおかない と相まって をおいてほかにない たりとも がてら そばから まじき ならでは を余儀なくされる".split()


def require(valid, where):
    if not valid:
        raise ValueError(where)


def fields(row, keys, where):
    require(isinstance(row, dict) and set(row) == set(keys.split()), f"{where}: wrong fields")
    for key, value in row.items():
        if key not in ("examples", "traps", "alt_readings"):
            require(isinstance(value, str) and value.strip() == value and value, f"{where}: invalid {key}")
    require(KANJI.search(row.get("zh", row.get("meaning_zh"))), f"{where}: Chinese gloss")
    require(re.search("[A-Za-z]", row.get("en", row.get("meaning_en"))), f"{where}: English gloss")


def validate(vocab, grammar):
    require(isinstance(vocab, list) and len(vocab) >= 2200, "Need >=2200 vocabulary entries")
    require(isinstance(grammar, list) and 180 <= len(grammar) <= 220, "Need 180–220 grammar entries")
    ids, surfaces, patterns = set(), {}, set()
    for rows, spec, prefix, width in ((vocab, VOCAB, "v", 4), (grammar, GRAMMAR, "g", 3)):
        for i, row in enumerate(rows, 1):
            key = f"ja-n1-{prefix}-{i:0{width}}"
            fields(row, "id lang level meaning_zh meaning_en " + spec, key)
            require(row["id"] == key and key not in ids, key + ": duplicate or out-of-order ID")
            ids.add(key)
            require((row["lang"], row["level"]) == ("ja", "jlpt-n1"), key + ": language/level")
            if prefix == "v":
                w, r, alt = row["surface"], row["reading"], row["alt_readings"]
                require(w not in surfaces, key + ": duplicate " + w)
                surfaces[w] = r
                kind = category(w)
                require(row["category"] == kind, key + ": category")
                require(isinstance(alt, list), key + ": alt_readings must be a list")
                allowed = "[ぁ-ゖ][ぁ-ゖー]*" if kind == "katakana_loan" else "[ぁ-ゖ]+"
                for reading in [r, *alt]:
                    require(isinstance(reading, str) and re.fullmatch(allowed, reading), key + ": kana")
                require(len(set([r, *alt])) == len(alt) + 1, key + ": repeated reading")
                require(row["romaji"] == romanize(r), key + ": romanization")
                require(row["traps"] == traps(w, r), key + ": traps")
            else:
                require(row["group"] in GROUPS, key + ": unknown group")
                require(row["pattern"] not in patterns, key + ": duplicate grammar pattern")
                patterns.add(row["pattern"])
                require(KANJI.search(row["nuance"]), key + ": missing Chinese note")
                require(isinstance(row["examples"], list) and row["examples"], key + ": examples")
                for example in row["examples"]:
                    fields(example, "jp zh en", key + " example")
                    require(re.search("[ぁ-ゖァ-ヶ]", example["jp"]), key + ": Japanese example")
    for line in FOCUS.strip().splitlines():
        w, readings, *_ = line.split()
        require(surfaces.get(w) == readings.split("/")[0], f"Missing or incorrect focus word {w}")
    for fragment in REQUIRED:
        require(any(fragment in p for p in patterns), "Missing " + fragment)
    for name, rows, label in (("vocab", vocab, "category"), ("grammar", grammar, "group")):
        counts = Counter(row[label] for row in rows)
        require(len(counts) == 3 if name == "vocab" else 8 <= len(counts) <= 10, name + ": coverage")
        print(f"{name}: {len(rows)} ({label})")
        for item, count in sorted(counts.items()):
            print(f"  {item}: {count}")


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8")
    validate(*(json.loads((DATA / f"ja-n1-{kind}.json").read_text(encoding="utf-8"))
               for kind in ("vocab", "grammar")))

