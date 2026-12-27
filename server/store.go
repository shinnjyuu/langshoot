package main

import (
	"context"
	"errors"
	"time"
)

var (
	errNotFound  = errors.New("not found")
	errDuplicate = errors.New("username already exists")
)

type Account struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	TokenVersion int64  `json:"-"`
}

type User struct {
	Account
	PasswordHash   string `json:"-"`
	CreatedAt      string `json:"created_at"`
	MasteredCount  int64  `json:"mastered_count"`
	BlindSpotCount int64  `json:"blind_spot_count"`
	AttemptCount   int64  `json:"attempt_count"`
}

type Progress struct {
	State        string     `json:"state"`
	CorrectCount int64      `json:"correct_count"`
	WrongCount   int64      `json:"wrong_count"`
	Streak       int64      `json:"streak"`
	LastAnswer   string     `json:"last_answer"`
	Note         string     `json:"note"`
	NextReviewAt *time.Time `json:"next_review_at"`
	Due          bool       `json:"due"`
	UpdatedAt    time.Time  `json:"-"`
}

func (p Progress) view(now time.Time) Progress {
	if p.State == "" {
		p.State = "unseen"
	}
	p.Due = p.State == "blind_spot" && (p.NextReviewAt == nil || !p.NextReviewAt.After(now))
	return p
}

// Both stores apply the same transition while holding the user's write lock.
type ProgressUpdate struct {
	Action, Answer, Note          string
	Correct, AutoMaster, StarOnly bool
}

func (u ProgressUpdate) apply(p Progress, now time.Time) Progress {
	schedule := func(delay time.Duration) {
		next := now.Add(delay)
		p.NextReviewAt = &next
	}
	p.UpdatedAt = now
	switch u.Action {
	case "reset":
		return Progress{State: "unseen"}
	case "note":
		if p.State == "" || p.State == "unseen" {
			p.State = "seen"
		}
		p.Note = u.Note
	case "known":
		p.State = "seen"
		p.CorrectCount++
		p.Streak++
		schedule(24 * time.Hour)
	case "master":
		p.State = "mastered"
		p.NextReviewAt = nil
		if u.Correct {
			p.CorrectCount++
			p.Streak++
			p.LastAnswer = u.Answer
		}
	case "blind":
		p.State = "blind_spot"
		p.Streak = 0
		if !u.StarOnly {
			p.WrongCount++
		}
		schedule(5 * time.Minute)
	case "answer":
		p.LastAnswer = u.Answer
		if !u.Correct {
			p.State = "blind_spot"
			p.WrongCount++
			p.Streak = 0
			schedule(5 * time.Minute)
			break
		}
		p.CorrectCount++
		p.Streak++
		p.NextReviewAt = nil
		switch {
		case u.AutoMaster || p.State == "blind_spot" && p.Streak >= 3:
			p.State = "mastered"
		case p.State != "blind_spot":
			p.State = "seen"
		case p.Streak == 1:
			schedule(4 * time.Hour)
		default:
			schedule(24 * time.Hour)
		}
	}
	return p.view(now)
}

type AINote struct {
	Raw       string
	UpdatedAt time.Time
}

type DashboardStats struct {
	KanjiTotal         int   `json:"kanji_total"`
	KanjiMastered      int   `json:"kanji_mastered"`
	KanjiBlind         int   `json:"kanji_blind"`
	KanjiSeen          int   `json:"kanji_seen"`
	KanaTotal          int   `json:"kana_total"`
	KanaMastered       int   `json:"kana_mastered"`
	KanaBlind          int   `json:"kana_blind"`
	KanaSeen           int   `json:"kana_seen"`
	KanaAdverbTotal    int   `json:"kana_adverb_total"`
	KanaAdverbMastered int   `json:"kana_adverb_mastered"`
	KanaAdverbBlind    int   `json:"kana_adverb_blind"`
	GrammarTotal       int   `json:"grammar_total"`
	GrammarMastered    int   `json:"grammar_mastered"`
	GrammarBlind       int   `json:"grammar_blind"`
	BlindTotal         int   `json:"blind_total"`
	BlindDue           int   `json:"blind_due"`
	MasteredTotal      int   `json:"mastered_total"`
	AttemptsTotal      int64 `json:"attempts_total"`
}

type Store interface {
	APIKey(context.Context) (string, error)
	SetAPIKey(context.Context, string) error
	Users(context.Context) ([]User, error)
	UserByName(context.Context, string) (User, error)
	AccountByID(context.Context, int64) (Account, error)
	CreateUser(ctx context.Context, name, hash string) (User, error)
	ResetPassword(ctx context.Context, id int64, hash string) error
	DeleteUser(context.Context, int64) error
	Progress(context.Context, int64) (map[string]Progress, error)
	UpdateProgress(ctx context.Context, uid int64, itemID string, update ProgressUpdate) (Progress, error)
	GetAINote(ctx context.Context, uid int64, itemID, mode string) (AINote, error)
	SaveAINote(ctx context.Context, uid int64, itemID, mode, raw string) error
}
