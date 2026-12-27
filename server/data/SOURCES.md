# Langshoot · Japanese N1 practice data

These are community N1 classifications and editorial practice selections. The [JLPT organizers](https://www.jlpt.jp/e/faq/) do not publish a current item-by-item syllabus. Coverage and level boundaries vary across lists. Treat the cards as study material. Neither the maintainers of the source lists nor the exam organizers endorse this set.

## Rebuilding

Run from the repository root with Python 3.10 or newer. The data tools use the standard library.

```sh
python scripts/build_data.py
python scripts/validate_data.py
```

The first command downloads the six pinned inputs listed in [sources.py](../../scripts/sources.py) from GitHub. It checks SHA-256 after CRLF normalization, caches the inputs under `.cache/`, runs the audits below and writes UTF-8 JSON with one record per line. A warm build and standalone validation both work offline. If updating a pin, review the file, the license, the checksums, and the N1 index mapping before rebuilding. IDs are deterministic within this edition. Adding or reordering items can renumber them, so migrate saved progress by spelling and reading or by grammar pattern before swapping editions.

## Vocabulary

- [Jamie Sinclair and contributors, open-anki-jlpt-decks, src/n1.csv](https://github.com/jamsinclair/open-anki-jlpt-decks/blob/1ad66734417aca9dbcca6b2d5ee440cb13ab3ba0/src/n1.csv) supplies the base spellings, readings and English glosses. [MIT](https://github.com/jamsinclair/open-anki-jlpt-decks/blob/1ad66734417aca9dbcca6b2d5ee440cb13ab3ba0/LICENSE) notice below. Its [acknowledgments](https://github.com/jamsinclair/open-anki-jlpt-decks/tree/1ad66734417aca9dbcca6b2d5ee440cb13ab3ba0#acknowledgements) trace the data via chyyran/jlpt-anki-decks to Jonathan Waller.
- JLPT classifications and vocabulary glosses adapted from [Jonathan Waller’s JLPT Resources](https://www.tanos.co.uk/jlpt/), used under [Creative Commons Attribution (CC BY)](https://www.tanos.co.uk/jlpt/sharing/). See also the [upstream data notice](https://github.com/wjdartmouth/JLPT/blob/0d1d3410bec90bd4098a7c72de820543cb4f707c/NOTICE.md). Keep this credit with redistributions.
- [lxl66566, Japanese-Chinese-thesaurus, final.json](https://github.com/lxl66566/Japanese-Chinese-thesaurus/blob/efa75deba396a5cd43d532d8a71dfca961b944af/final.json) supplies Simplified Chinese glosses, reading variants and parts of speech. The compiler publishes the aggregate under [The Unlicense](https://github.com/lxl66566/Japanese-Chinese-thesaurus/blob/efa75deba396a5cd43d532d8a71dfca961b944af/LICENSE). Its [README](https://github.com/lxl66566/Japanese-Chinese-thesaurus/tree/efa75deba396a5cd43d532d8a71dfca961b944af) describes multiple GitHub inputs without per-entry attribution.

[vocab.py](../../scripts/vocab.py) cleans contextual annotations and favors kanji among variant spellings. It joins on spelling and kana for kanji, checking for an optional する in the glossary. Kana spellings must agree with their normalized reading. Of 2,699 deck rows, 1,981 match the glossary before deduplication and editorial changes. Homographs with conflicting readings are excluded unless explicitly resolved. `EXTRA` supplies supplemental Chinese glosses and POS for deck entries. `FOCUS` contains original additions and corrections, including the requested advanced traps. Of the 2,509 released spellings, 22 are editorial additions outside the cleaned base deck.

Readings use hiragana, preserving ー on loanwords. Typing romanization preserves ou and ei, expands ー and disambiguates syllabic n before vowels and y with an apostrophe. POS abbreviations include n (noun), vs (suru verb), v1 (ichidan), v5 (godan), adj-i, adj-na, adj-pn (prenominal), adv, conj, int and exp. The kana_adverb drill also includes other hiragana-only expressions. Trap tags describe spelling heuristics. Alternate readings refer to the selected sense, with no attempt to list every homograph.

## Grammar

[panda-pig, jlpt-grammar-cards, src/data/grammar.json](https://github.com/panda-pig/jlpt-grammar-cards/blob/be96020c693d3a6f949912d69700e877be678ac8/src/data/grammar.json) supplies the base inventory, bilingual definitions, notes and trilingual examples under [MIT](https://github.com/panda-pig/jlpt-grammar-cards/blob/be96020c693d3a6f949912d69700e877be678ac8/LICENSE). [grammar.py](../../scripts/grammar.py) selects 200 of its 252 N1 cards by zero-based index within the pinned N1 slice, consolidates variants, normalizes formation rules into Japanese and assigns ten semantic groups. It replaces selected rules, notes, glosses and examples. For the eight retained patterns tagged 一册合格, the glosses, notes and example triples are written afresh. No textbook files are used. Ten additional lessons in `LESSONS` contain original explanations and examples, including ～がてら.

## Cross-checks

These open references are used for comparison only. Their dictionary entries, explanations and sentences are not copied into either JSON file.

- [Japanese Language Data](https://github.com/jkindrix/japanese-language-data/blob/04014e06019fc9d4af76e6dbb64ec709fe863c4d/data/grammar/grammar.json), © 2026 Justin Kindrix and contributors, [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/). The build checks 87 curated links to N1 grammar IDs against the independent inventory. See the [authors’ attribution file](https://github.com/jkindrix/japanese-language-data/blob/04014e06019fc9d4af76e6dbb64ec709fe863c4d/ATTRIBUTION.md).
- [OpenJLPT contributors, N1 vocabulary and grammar](https://github.com/wjdartmouth/JLPT/tree/0d1d3410bec90bd4098a7c72de820543cb4f707c/data/json), [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/). The [source notice](https://github.com/wjdartmouth/JLPT/blob/0d1d3410bec90bd4098a7c72de820543cb4f707c/NOTICE.md) credits Jonathan Waller, [JMdict](https://www.edrdg.org/jmdict/j_jmdict.html) and [KANJIDIC2](https://www.edrdg.org/wiki/KANJIDIC_Project.html) of [EDRDG](https://www.edrdg.org/edrdg/licence.html), and [Tatoeba](https://tatoeba.org/). The audit finds 2,292 exact spelling and primary-or-alternate reading matches and 108 normalized pattern matches. OpenJLPT shares Waller ancestry with the base list.

The grammar checks overlap. Counts measure inventory agreement, not linguistic review of translations. Differences can reflect orthography, sense, alternate readings or level judgments. The full release has not undergone independent native-speaker review.

## MIT notices

Langshoot’s original additions follow the repository [MIT license](../../LICENSE). Retain the third-party credits above and the following notices for the deck and grammar cards respectively.

```text
MIT License

Copyright (c) 2020 Jamie Sinclair
Copyright (c) 2026 panda-pig

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```
