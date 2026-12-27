package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

//go:embed data/ja-n1-vocab.json data/ja-n1-grammar.json
var data embed.FS

const defaultTrack = "ja-jlpt-n1"

type Track struct {
	ID                string `json:"id"`
	Lang              string `json:"lang"`
	Level             string `json:"level"`
	Title             string `json:"title"`
	VocabCount        int    `json:"vocab_count"`
	KanjiReadingCount int    `json:"kanji_reading_count"`
	KanaAdverbCount   int    `json:"kana_adverb_count"`
	KatakanaLoanCount int    `json:"katakana_loan_count"`
	GrammarCount      int    `json:"grammar_count"`
	items             []catalogItem
	groups            []grammarGroup
}

type VocabItem struct {
	ID          string   `json:"id"`
	Lang        string   `json:"lang"`
	Level       string   `json:"level"`
	Surface     string   `json:"surface"`
	Reading     string   `json:"reading"`
	AltReadings []string `json:"alt_readings"`
	Romaji      string   `json:"romaji"`
	POS         string   `json:"pos"`
	MeaningZH   string   `json:"meaning_zh"`
	MeaningEN   string   `json:"meaning_en"`
	Category    string   `json:"category"`
	Traps       []string `json:"traps"`
}

type GrammarItem struct {
	ID         string `json:"id"`
	Lang       string `json:"lang"`
	Level      string `json:"level"`
	Pattern    string `json:"pattern"`
	Connection string `json:"connection"`
	MeaningZH  string `json:"meaning_zh"`
	MeaningEN  string `json:"meaning_en"`
	Group      string `json:"group"`
	Nuance     string `json:"nuance"`
	Examples   []struct {
		JP string `json:"jp"`
		ZH string `json:"zh"`
		EN string `json:"en"`
	} `json:"examples"`
}

type grammarGroup struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type catalogItem struct {
	ID      string       `json:"-"`
	Kind    string       `json:"kind"`
	Vocab   *VocabItem   `json:"vocab"`
	Grammar *GrammarItem `json:"grammar"`
	search  string
}

type Catalog struct {
	Tracks    []*Track
	byTrack   map[string]*Track
	byID      map[string]catalogItem
	demoItems []*VocabItem
}

func loadCatalog() (*Catalog, error) {
	var vocab []VocabItem
	var grammar []GrammarItem
	for file, dest := range map[string]any{"data/ja-n1-vocab.json": &vocab, "data/ja-n1-grammar.json": &grammar} {
		b, err := data.ReadFile(file)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(b, dest); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	}
	c := &Catalog{byTrack: make(map[string]*Track), byID: make(map[string]catalogItem)}
	track := &Track{ID: defaultTrack, Lang: "ja", Level: "jlpt-n1", Title: "日本語 · JLPT N1"}
	if err := c.addTrack(track, vocab, grammar); err != nil {
		return nil, err
	}
	c.demoItems = track.demo()
	return c, nil
}

func (c *Catalog) addTrack(t *Track, vocab []VocabItem, grammar []GrammarItem) error {
	if c.byTrack[t.ID] != nil {
		return fmt.Errorf("duplicate track %q", t.ID)
	}
	c.Tracks = append(c.Tracks, t)
	c.byTrack[t.ID] = t
	add := func(item catalogItem, lang, level string, fields ...string) error {
		if item.ID == "" || c.byID[item.ID].ID != "" || lang != t.Lang || level != t.Level {
			return fmt.Errorf("invalid or duplicate item %q", item.ID)
		}
		item.search = strings.ToLower(strings.Join(fields, "\n"))
		c.byID[item.ID] = item
		t.items = append(t.items, item)
		return nil
	}
	t.VocabCount, t.GrammarCount = len(vocab), len(grammar)
	for i := range vocab {
		v := &vocab[i]
		switch v.Category {
		case "kanji_reading":
			t.KanjiReadingCount++
		case "kana_adverb":
			t.KanaAdverbCount++
		case "katakana_loan":
			t.KatakanaLoanCount++
		default:
			return fmt.Errorf("unknown category %q", v.Category)
		}
		if err := add(catalogItem{ID: v.ID, Kind: "vocab", Vocab: v}, v.Lang, v.Level, v.Surface, v.Reading, v.Romaji, v.MeaningZH, v.MeaningEN); err != nil {
			return err
		}
	}
	groups := make(map[string]int)
	for i := range grammar {
		g := &grammar[i]
		if err := add(catalogItem{ID: g.ID, Kind: "grammar", Grammar: g}, g.Lang, g.Level, g.Pattern, g.Connection, g.MeaningZH, g.MeaningEN, g.Nuance); err != nil {
			return err
		}
		idx, ok := groups[g.Group]
		if !ok {
			idx = len(t.groups)
			groups[g.Group] = idx
			t.groups = append(t.groups, grammarGroup{Name: g.Group})
		}
		t.groups[idx].Count++
	}
	return nil
}

func (t *Track) demo() []*VocabItem {
	preferred := []string{"踏襲", "蔑ろ", "滞る", "侮る", "刷新", "捗る", "綻びる", "唆す"}
	var items []*VocabItem
	for _, surface := range preferred {
		for _, item := range t.items {
			if v := item.Vocab; v != nil && v.Category == "kanji_reading" && v.Surface == surface {
				items = append(items, v)
				break
			}
		}
	}
	for _, item := range t.items {
		if len(items) == len(preferred) {
			break
		}
		if v := item.Vocab; v != nil && v.Category == "kanji_reading" && len(v.Traps) > 0 && !slices.Contains(items, v) {
			items = append(items, v)
		}
	}
	return items
}

func (v *VocabItem) matches(category, trap string) bool {
	if trap != "" && !slices.Contains(v.Traps, trap) {
		return false
	}
	return category == "" || category == "all" || category == v.Category ||
		category == "all_kana" && v.Category != "kanji_reading"
}

func normalizeReading(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'ァ' && r <= 'ヶ' {
			return r - ('ァ' - 'ぁ')
		}
		if r >= '！' && r <= '～' {
			return r - 0xfee0
		}
		return r // In particular, keep the prolonged sound mark ー.
	}, strings.TrimSpace(s))
}

func (v *VocabItem) matchReading(answer string) bool {
	if answer == normalizeReading(v.Reading) {
		return true
	}
	for _, alt := range v.AltReadings {
		if answer == normalizeReading(alt) {
			return true
		}
	}
	return false
}
