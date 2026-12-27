package main

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"sync"
	"time"
)

type InMemoryStore struct {
	mu       sync.Mutex
	key      string
	nextUser int64
	users    map[int64]User
	progress map[int64]map[string]Progress
	notes    map[int64]map[noteKey]AINote
}

type noteKey struct{ itemID, mode string }

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		users:    make(map[int64]User),
		progress: make(map[int64]map[string]Progress),
		notes:    make(map[int64]map[noteKey]AINote),
	}
}

func (s *InMemoryStore) APIKey(context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.key, nil
}

func (s *InMemoryStore) SetAPIKey(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.key = key
	return nil
}

func (s *InMemoryStore) Users(context.Context) ([]User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	users := make([]User, 0, len(s.users))
	for _, u := range s.users {
		for _, p := range s.progress[u.ID] {
			if p.State == "mastered" {
				u.MasteredCount++
			}
			if p.State == "blind_spot" {
				u.BlindSpotCount++
			}
			u.AttemptCount += p.WrongCount + p.CorrectCount
		}
		u.PasswordHash = ""
		users = append(users, u)
	}
	slices.SortFunc(users, func(a, b User) int { return cmp.Compare(a.ID, b.ID) })
	return users, nil
}

func (s *InMemoryStore) find(name string) (User, error) {
	key := strings.ToLower(name)
	for _, u := range s.users {
		if strings.ToLower(u.Username) == key {
			return u, nil
		}
	}
	return User{}, errNotFound
}

func (s *InMemoryStore) UserByName(_ context.Context, name string) (User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.find(name)
}

func (s *InMemoryStore) AccountByID(_ context.Context, id int64) (Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[id]
	if !ok {
		return Account{}, errNotFound
	}
	return u.Account, nil
}

func (s *InMemoryStore) CreateUser(_ context.Context, name, hash string) (User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.find(name); err == nil {
		return User{}, errDuplicate
	}
	s.nextUser++
	u := User{Account: Account{ID: s.nextUser, Username: name}, PasswordHash: hash, CreatedAt: time.Now().UTC().Format(time.DateOnly)}
	s.users[u.ID] = u
	s.progress[u.ID] = make(map[string]Progress)
	s.notes[u.ID] = make(map[noteKey]AINote)
	return u, nil
}

func (s *InMemoryStore) ResetPassword(_ context.Context, id int64, hash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[id]
	if !ok {
		return errNotFound
	}
	u.PasswordHash = hash
	u.TokenVersion++
	s.users[id] = u
	return nil
}

func (s *InMemoryStore) DeleteUser(_ context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[id]; !ok {
		return errNotFound
	}
	delete(s.progress, id)
	delete(s.notes, id)
	delete(s.users, id)
	return nil
}

func cloneProgress(p Progress) Progress {
	if p.NextReviewAt != nil {
		next := *p.NextReviewAt
		p.NextReviewAt = &next
	}
	return p
}

func (s *InMemoryStore) Progress(_ context.Context, uid int64) (map[string]Progress, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows := s.progress[uid]
	out := make(map[string]Progress, len(rows))
	for id, p := range rows {
		out[id] = cloneProgress(p)
	}
	return out, nil
}

func (s *InMemoryStore) UpdateProgress(_ context.Context, uid int64, itemID string, u ProgressUpdate) (Progress, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, ok := s.progress[uid]
	if !ok {
		return Progress{}, errNotFound
	}
	p := u.apply(rows[itemID], time.Now().UTC().Truncate(time.Microsecond))
	if u.Action == "reset" {
		delete(rows, itemID)
	} else {
		rows[itemID] = p
	}
	return cloneProgress(p), nil
}

func (s *InMemoryStore) GetAINote(_ context.Context, uid int64, itemID, mode string) (AINote, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	note, ok := s.notes[uid][noteKey{itemID, mode}]
	if !ok {
		return AINote{}, errNotFound
	}
	return note, nil
}

func (s *InMemoryStore) SaveAINote(_ context.Context, uid int64, itemID, mode, raw string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[uid]; !ok {
		return errNotFound
	}
	s.notes[uid][noteKey{itemID, mode}] = AINote{raw, time.Now().UTC().Truncate(time.Microsecond)}
	return nil
}
