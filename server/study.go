package main

import (
	"cmp"
	"errors"
	"math/rand/v2"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

func (a *api) demo(w http.ResponseWriter, r *http.Request) {
	respond(w, 200, object{"track_id": defaultTrack, "items": a.catalog.demoItems})
}

type studyView struct {
	track    *Track
	query    url.Values
	progress map[string]Progress
}

func (a *api) study(w http.ResponseWriter, r *http.Request, user Account) *studyView {
	q := r.URL.Query()
	track := a.catalog.byTrack[cmp.Or(q.Get("track"), defaultTrack)]
	if track == nil {
		failCode(w, 404, "TRACK_NOT_FOUND", "课程不存在")
		return nil
	}
	rows, err := a.store.Progress(r.Context(), user.ID)
	if err != nil {
		internalError(w)
		return nil
	}
	now := time.Now()
	for id, p := range rows {
		rows[id] = p.view(now)
	}
	return &studyView{track, q, rows}
}

func (s *studyView) get(id string) Progress {
	if p, ok := s.progress[id]; ok {
		return p
	}
	return Progress{State: "unseen"}
}

func (a *api) dashboard(w http.ResponseWriter, r *http.Request, user Account) {
	s := a.study(w, r, user)
	if s == nil {
		return
	}
	key, err := a.store.APIKey(r.Context())
	if err != nil {
		internalError(w)
		return
	}
	t := s.track
	stats := DashboardStats{
		KanjiTotal: t.KanjiReadingCount, GrammarTotal: t.GrammarCount,
		KanaTotal: t.KanaAdverbCount + t.KatakanaLoanCount, KanaAdverbTotal: t.KanaAdverbCount,
	}
	traps := map[string]int{"long_vowel": 0, "geminate": 0, "voiced": 0, "okurigana": 0}
	for _, item := range t.items {
		p, ok := s.progress[item.ID]
		if !ok {
			continue
		}
		stats.AttemptsTotal += p.CorrectCount + p.WrongCount
		v := item.Vocab
		switch p.State {
		case "mastered":
			stats.MasteredTotal++
			switch {
			case v == nil:
				stats.GrammarMastered++
			case v.Category == "kanji_reading":
				stats.KanjiMastered++
			default:
				stats.KanaMastered++
				if v.Category == "kana_adverb" {
					stats.KanaAdverbMastered++
				}
			}
		case "blind_spot":
			stats.BlindTotal++
			if p.Due {
				stats.BlindDue++
			}
			switch {
			case v == nil:
				stats.GrammarBlind++
			case v.Category == "kanji_reading":
				stats.KanjiBlind++
			default:
				stats.KanaBlind++
				if v.Category == "kana_adverb" {
					stats.KanaAdverbBlind++
				}
			}
			if v != nil {
				for _, trap := range v.Traps {
					traps[trap]++
				}
			}
		case "seen":
			if v != nil {
				if v.Category == "kanji_reading" {
					stats.KanjiSeen++
				} else {
					stats.KanaSeen++
				}
			}
		}
	}
	respond(w, 200, object{"track": t, "stats": stats, "trap_blind_counts": traps, "ai_configured": key != ""})
}

func pageLimit(value string, fallback, ceiling int) int {
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 {
		return fallback
	}
	return min(n, ceiling)
}

type queueItem struct {
	catalogItem
	Progress Progress `json:"progress"`
}

func reviewOrder(a, b queueItem) int {
	x, y := a.Progress, b.Progress
	if x.Due != y.Due {
		if x.Due {
			return -1
		}
		return 1
	}
	return cmp.Or(cmp.Compare(y.WrongCount, x.WrongCount), y.UpdatedAt.Compare(x.UpdatedAt), strings.Compare(a.ID, b.ID))
}

func (s *studyView) blindSpots(kind string, dueOnly bool, limit int) ([]queueItem, int) {
	items := []queueItem{}
	for _, item := range s.track.items {
		p := s.progress[item.ID]
		if p.State != "blind_spot" || dueOnly && !p.Due || kind != "all" && kind != item.Kind {
			continue
		}
		items = append(items, queueItem{item, p})
	}
	slices.SortFunc(items, reviewOrder)
	offset, _ := strconv.Atoi(s.query.Get("offset"))
	offset = min(max(0, offset), len(items))
	return items[offset : offset+min(limit, len(items)-offset)], len(items)
}

func (s *studyView) practice(category, trap string, limit int) ([]queueItem, int) {
	var due []queueItem
	var unseen, seen []int
	remaining := 0
	for index, item := range s.track.items {
		if item.Vocab == nil || !item.Vocab.matches(category, trap) {
			continue
		}
		p := s.get(item.ID)
		if p.State == "mastered" {
			continue
		}
		remaining++
		switch p.State {
		case "blind_spot":
			if p.Due {
				due = append(due, queueItem{item, p})
			}
		case "unseen":
			unseen = append(unseen, index)
		case "seen":
			seen = append(seen, index)
		}
	}
	slices.SortFunc(due, reviewOrder)
	items := make([]queueItem, 0, limit)
	items = append(items, due[:min(len(due), max(1, limit*35/100))]...)
	for _, pool := range [][]int{unseen, seen} {
		// Only shuffle the requested prefix of each pool.
		for i := 0; i < len(pool) && len(items) < limit; i++ {
			j := i + rand.IntN(len(pool)-i)
			pool[i], pool[j] = pool[j], pool[i]
			item := s.track.items[pool[i]]
			items = append(items, queueItem{item, s.get(item.ID)})
		}
	}
	return items, remaining
}

func (a *api) queue(w http.ResponseWriter, r *http.Request, user Account) {
	s := a.study(w, r, user)
	if s == nil {
		return
	}
	q := s.query
	mode := cmp.Or(q.Get("mode"), "reading_shoot")
	limit := pageLimit(q.Get("limit"), 25, 100)
	var items []queueItem
	var total int
	switch mode {
	case "reading_shoot":
		trap := q.Get("trap")
		switch trap {
		case "", "long_vowel", "geminate", "voiced", "okurigana":
		default:
			failCode(w, 400, "INVALID_TRAP", "无效的读音陷阱")
			return
		}
		items, total = s.practice("kanji_reading", trap, limit)
	case "rapid_screen":
		category := cmp.Or(q.Get("category"), "kana_adverb")
		switch category {
		case "kana_adverb", "katakana_loan", "all_kana", "all":
		default:
			failCode(w, 400, "INVALID_CATEGORY", "无效的分类")
			return
		}
		items, total = s.practice(category, "", limit)
	case "blind_spots":
		kind := cmp.Or(q.Get("kind"), "all")
		if kind != "all" && kind != "vocab" && kind != "grammar" {
			failCode(w, 400, "INVALID_KIND", "无效的题型")
			return
		}
		only := q.Get("due_only")
		items, total = s.blindSpots(kind, only == "1" || only == "true", pageLimit(q.Get("limit"), 25, 500))
	default:
		failCode(w, 400, "INVALID_MODE", "无效的练习模式")
		return
	}
	respond(w, 200, object{"mode": mode, "total_remaining": total, "items": items})
}

func (s *studyView) reference(kind string) ([]object, int) {
	q := s.query
	state, category, trap, group := q.Get("state"), q.Get("category"), q.Get("trap"), q.Get("group")
	search := strings.ToLower(strings.TrimSpace(q.Get("q")))
	limit, offset := s.track.GrammarCount, 0
	if kind == "vocab" {
		limit = pageLimit(q.Get("limit"), 50, 200)
		offset, _ = strconv.Atoi(q.Get("offset"))
	}
	items := make([]object, 0, limit)
	total := 0
	for _, item := range s.track.items {
		if item.Kind != kind || !strings.Contains(item.search, search) {
			continue
		}
		if item.Vocab != nil && !item.Vocab.matches(category, trap) || item.Grammar != nil && group != "" && item.Grammar.Group != group {
			continue
		}
		p := s.get(item.ID)
		if state != "" && state != "all" && state != p.State {
			continue
		}
		total++
		if total <= offset || len(items) >= limit {
			continue
		}
		if kind == "grammar" {
			items = append(items, object{"grammar": item.Grammar, "progress": p})
		} else {
			items = append(items, object{"vocab": item.Vocab, "progress": p})
		}
	}
	return items, total
}

func (a *api) vocab(w http.ResponseWriter, r *http.Request, user Account) {
	s := a.study(w, r, user)
	if s == nil {
		return
	}
	items, total := s.reference("vocab")
	respond(w, 200, object{"items": items, "total": total})
}

func (a *api) grammar(w http.ResponseWriter, r *http.Request, user Account) {
	s := a.study(w, r, user)
	if s == nil {
		return
	}
	items, total := s.reference("grammar")
	respond(w, 200, object{"items": items, "total": total, "groups": s.track.groups})
}

func (a *api) item(w http.ResponseWriter, id string) (catalogItem, bool) {
	item, ok := a.catalog.byID[id]
	if !ok {
		failCode(w, 404, "ITEM_NOT_FOUND", "学习条目不存在")
	}
	return item, ok
}

func storeWriteOK(w http.ResponseWriter, err error) bool {
	if errors.Is(err, errNotFound) {
		userDeleted(w)
	} else if err != nil {
		internalError(w)
	}
	return err == nil
}

func (a *api) attempt(w http.ResponseWriter, r *http.Request, user Account) {
	var in struct {
		ItemID     string `json:"item_id"`
		Action     string `json:"action"`
		Answer     string `json:"answer"`
		AutoMaster bool   `json:"auto_master"`
		StarOnly   bool   `json:"star_only"`
	}
	if !readJSON(w, r, &in, false) {
		return
	}
	item, ok := a.item(w, in.ItemID)
	if !ok {
		return
	}
	u := ProgressUpdate{Action: in.Action, Answer: normalizeReading(in.Answer), AutoMaster: in.AutoMaster, StarOnly: in.StarOnly}
	switch in.Action {
	case "answer":
		if item.Vocab == nil {
			failCode(w, 400, "INVALID_ACTION", "仅词汇支持读音作答")
			return
		}
		if u.Answer == "" {
			failCode(w, 400, "EMPTY_ANSWER", "请输入读音")
			return
		}
	case "known", "master", "blind", "reset":
	default:
		failCode(w, 400, "INVALID_ACTION", "无效的操作")
		return
	}
	if len(u.Answer) > 4096 {
		failCode(w, 400, "ANSWER_TOO_LONG", "读音过长")
		return
	}
	expected, alts := "", []string{}
	if v := item.Vocab; v != nil {
		expected, alts = v.Reading, v.AltReadings
		u.Correct = v.matchReading(u.Answer)
	}
	p, err := a.store.UpdateProgress(r.Context(), user.ID, item.ID, u)
	if !storeWriteOK(w, err) {
		return
	}
	respond(w, 200, object{"ok": true, "correct": u.Correct, "submitted": u.Answer, "expected": expected, "alt_readings": alts, "progress": p})
}

func (a *api) note(w http.ResponseWriter, r *http.Request, user Account) {
	var in struct {
		ItemID string `json:"item_id"`
		Note   string `json:"note"`
	}
	if !readJSON(w, r, &in, false) {
		return
	}
	if _, ok := a.item(w, in.ItemID); !ok {
		return
	}
	if utf8.RuneCountInString(in.Note) > 500 {
		failCode(w, 400, "NOTE_TOO_LONG", "笔记不能超过 500 字")
		return
	}
	p, err := a.store.UpdateProgress(r.Context(), user.ID, in.ItemID, ProgressUpdate{Action: "note", Note: in.Note})
	if !storeWriteOK(w, err) {
		return
	}
	respond(w, 200, object{"ok": true, "note": p.Note})
}
