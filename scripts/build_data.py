"""Fetch, normalize and validate before replacing either release file."""
import json
import sys

from grammar import grammar_rows
from validate_data import DATA, validate
from sources import source
from vocab import hira, vocabulary


def audit(vocab, grammar):
    """Count independent N1 matches. Never import OpenJLPT glosses or example text."""
    pairs = {(x["word"], hira(x["reading"])) for x in json.loads(source("audit_vocab.json"))}
    matched = sum(any((x["surface"], r) in pairs for r in [x["reading"], *x["alt_readings"]])
                  for x in vocab)

    def variants(pattern):
        pattern = pattern.replace("〜", "～").replace("(よ)", "よ").replace(" / ", "／")
        for a, b in (("（", ""), ("）", ""), ("(", ""), (")", ""), ("済まない", "すまない"),
                     ("嫌い", "きらい"), ("限りだ", "かぎりだ"), ("甲斐", "かい"),
                     ("引き換え", "ひきかえ"), ("増して", "まして")):
            pattern = pattern.replace(a, b)
        return set(pattern.split("／"))

    patterns = set()
    for item in json.loads(source("audit_grammar.json")):
        patterns.update(variants(item["pattern"]))
    aligned = sum(bool(variants(x["pattern"]) & patterns) for x in grammar)
    print(f"OpenJLPT N1 audit: {matched} spelling/reading pairs, {aligned} matching grammar patterns")
    if matched < 2200 or aligned < 80:
        raise ValueError("Unexpected drop in N1 agreement")


def main():
    vocab, grammar = list(vocabulary()), list(grammar_rows())
    validate(vocab, grammar)
    audit(vocab, grammar)
    DATA.mkdir(exist_ok=True, parents=True)
    for kind, rows in (("vocab", vocab), ("grammar", grammar)):
        lines = [json.dumps(row, ensure_ascii=False) for row in rows]
        (DATA / f"ja-n1-{kind}.json").write_text(
            "[\n" + ",\n".join("  " + line for line in lines) + "\n]\n", encoding="utf-8", newline="\n"
        )


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8")
    main()
