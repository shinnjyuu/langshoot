package main

import (
	"crypto/rand"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestStoreContract(t *testing.T) {
	t.Run("memory", func(t *testing.T) { storeContract(t, NewInMemoryStore()) })
	// Opt in with an isolated, empty test schema. Never use the application DSN.
	if dsn := os.Getenv("LANGSHOOT_TEST_MYSQL_DSN"); dsn != "" {
		t.Run("mysql", func(t *testing.T) {
			s, err := openMySQL(t.Context(), dsn)
			if err != nil {
				t.Fatal(err)
			}
			defer s.db.Close()
			storeContract(t, s)
		})
	}
}

func storeContract(t *testing.T, s Store) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	users, err := s.Users(ctx)
	must(err)
	key, err := s.APIKey(ctx)
	must(err)
	if len(users) != 0 || key != "" {
		t.Fatal("expected an empty test schema")
	}
	must(s.SetAPIKey(ctx, "temporary"))
	defer s.SetAPIKey(ctx, "")
	must(s.SetAPIKey(ctx, "second"))
	if key, err = s.APIKey(ctx); err != nil || key != "second" {
		t.Fatal("settings upsert failed")
	}
	name := "学" + rand.Text()
	u, err := s.CreateUser(ctx, name, "hash")
	must(err)
	defer s.DeleteUser(ctx, u.ID)
	if _, err := s.CreateUser(ctx, strings.ToUpper(name), "hash"); !errors.Is(err, errDuplicate) {
		t.Fatal(err)
	}
	got, err := s.UserByName(ctx, strings.ToLower(name))
	must(err)
	if got.Username != name || got.PasswordHash != "hash" {
		t.Fatal(got)
	}
	must(s.ResetPassword(ctx, u.ID, "new"))
	account, err := s.AccountByID(ctx, u.ID)
	must(err)
	if account.TokenVersion != 1 {
		t.Fatal(account)
	}
	const id = "ja-n1-v-0353"
	const mode = "nuance:zh"
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			update := ProgressUpdate{Action: "answer", Answer: "ちがう"}
			if i == 0 {
				update = ProgressUpdate{Action: "note", Note: "漢字 📖"}
			}
			if _, err := s.UpdateProgress(ctx, u.ID, id, update); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	rows, err := s.Progress(ctx, u.ID)
	must(err)
	p := rows[id]
	if p.WrongCount != 19 || p.Note != "漢字 📖" || p.State != "blind_spot" || p.LastAnswer != "ちがう" || p.NextReviewAt == nil {
		t.Fatal(p)
	}
	*p.NextReviewAt = time.Time{}
	rows, err = s.Progress(ctx, u.ID)
	must(err)
	if rows[id].NextReviewAt.IsZero() {
		t.Fatal("snapshot mutated stored time")
	}
	users, err = s.Users(ctx)
	must(err)
	if len(users) != 1 || users[0].BlindSpotCount != 1 || users[0].AttemptCount != 19 || users[0].PasswordHash != "" {
		t.Fatal(users)
	}
	_, err = s.UpdateProgress(ctx, u.ID, id, ProgressUpdate{Action: "reset"})
	must(err)
	rows, err = s.Progress(ctx, u.ID)
	must(err)
	if len(rows) != 0 {
		t.Fatal(rows)
	}
	_, err = s.UpdateProgress(ctx, u.ID, id, ProgressUpdate{Action: "master"})
	must(err)
	must(s.SaveAINote(ctx, u.ID, id, mode, "{}"))
	must(s.SaveAINote(ctx, u.ID, id, mode, sampleInsight))
	ai, err := s.GetAINote(ctx, u.ID, id, mode)
	must(err)
	if ai.Raw != sampleInsight {
		t.Fatal(ai)
	}
	must(s.DeleteUser(ctx, u.ID))
	rows, err = s.Progress(ctx, u.ID)
	must(err)
	if len(rows) != 0 {
		t.Fatal("orphan progress")
	}
	_, err = s.GetAINote(ctx, u.ID, id, mode)
	if !errors.Is(err, errNotFound) {
		t.Fatal("orphan insight")
	}
	if err = s.SaveAINote(ctx, u.ID, id, mode, "{}"); !errors.Is(err, errNotFound) {
		t.Fatal(err)
	}
	if _, err = s.UpdateProgress(ctx, u.ID, id, ProgressUpdate{Action: "blind"}); !errors.Is(err, errNotFound) {
		t.Fatal(err)
	}
	if err = s.DeleteUser(ctx, u.ID); !errors.Is(err, errNotFound) {
		t.Fatal(err)
	}
}
