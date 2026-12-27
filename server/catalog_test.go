package main

import (
	"slices"
	"testing"
	"time"
)

func testCatalog(t *testing.T) *Catalog {
	t.Helper()
	c, err := loadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestEmbeddedCatalog(t *testing.T) {
	c := testCatalog(t)
	if len(c.Tracks) != 1 || len(c.byID) != 2719 {
		t.Fatal("unexpected catalog size")
	}
	track := c.byTrack[defaultTrack]
	if track.VocabCount != 2509 || track.GrammarCount != 210 || track.KanjiReadingCount != 2178 || track.KanaAdverbCount != 181 || track.KatakanaLoanCount != 150 {
		t.Fatal("incorrect track totals")
	}
	var demo []string
	for _, v := range track.demo() {
		if v.Category != "kanji_reading" || len(v.Traps) == 0 || c.byID[v.ID].Vocab != v {
			t.Fatal(v)
		}
		demo = append(demo, v.Surface)
	}
	if !slices.Equal(demo, []string{"踏襲", "蔑ろ", "滞る", "侮る", "刷新", "捗る", "綻びる", "唆す"}) {
		t.Fatal(demo)
	}
	if got := normalizeReading("　コーヒー トウシュウ ＡＢＣ "); got != "こーひー とうしゅう ABC" {
		t.Fatal(got)
	}
}

func TestReviewSchedule(t *testing.T) {
	now := time.Unix(12345, 0).UTC()
	p := ProgressUpdate{Action: "blind"}.apply(Progress{}, now)
	if p.view(now).Due || !p.view(now.Add(5*time.Minute)).Due {
		t.Fatal(p)
	}
	for i, delay := range []time.Duration{4 * time.Hour, 24 * time.Hour, 0} {
		p = ProgressUpdate{Action: "answer", Correct: true}.apply(p, now)
		if p.Streak != int64(i+1) || p.WrongCount != 1 {
			t.Fatal(p)
		}
		if delay == 0 {
			if p.State != "mastered" || p.NextReviewAt != nil {
				t.Fatal(p)
			}
		} else if p.State != "blind_spot" || !p.NextReviewAt.Equal(now.Add(delay)) {
			t.Fatal(p)
		}
	}
}

func TestQueuePriorities(t *testing.T) {
	track := testCatalog(t).Tracks[0]
	s := studyView{track: track, progress: map[string]Progress{}}
	n := 0
	for _, item := range track.items {
		if item.Vocab == nil || item.Vocab.Category != "kanji_reading" {
			continue
		}
		n++
		p := Progress{State: "mastered"}
		switch {
		case n <= 8:
			p = Progress{State: "blind_spot", Due: n <= 7, WrongCount: int64(n), UpdatedAt: time.Unix(int64(n), 0)}
		case n <= 12:
			continue
		case n <= 17:
			p.State = "seen"
		}
		s.progress[item.ID] = p
	}
	items, total := s.practice("kanji_reading", "", 10)
	if total != 17 || len(items) != 10 {
		t.Fatal(total, len(items))
	}
	for i, it := range items {
		want := "blind_spot"
		if i >= 7 {
			want = "seen"
		} else if i >= 3 {
			want = "unseen"
		}
		if it.Progress.State != want {
			t.Fatal(i, it.Progress)
		}
	}
	blind, total := s.blindSpots("all", false, 500)
	if total != 8 || blind[0].Progress.WrongCount != 7 || blind[7].Progress.Due {
		t.Fatal(blind)
	}
	if due, total := s.blindSpots("vocab", true, 2); total != 7 || len(due) != 2 {
		t.Fatal(due, total)
	}
}
