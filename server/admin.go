package main

import (
	"errors"
	"net/http"
	"regexp"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func maskKey(key string) string {
	if key == "" {
		return ""
	}
	runes := []rune(key)
	if len(runes) <= 11 {
		return "••••••••"
	}
	return string(runes[:7]) + "••••••••" + string(runes[len(runes)-4:])
}

func keyInfo(key string) object {
	return object{"configured": key != "", "masked_key": maskKey(key), "model": deepseekModel}
}

func (a *api) overview(w http.ResponseWriter, r *http.Request) {
	users, err := a.store.Users(r.Context())
	if err != nil {
		internalError(w)
		return
	}
	key, err := a.store.APIKey(r.Context())
	if err != nil {
		internalError(w)
		return
	}
	var attempts, mastered, blind int64
	for _, u := range users {
		attempts += u.AttemptCount
		mastered += u.MasteredCount
		blind += u.BlindSpotCount
	}
	var vocab, grammar int
	for _, track := range a.catalog.Tracks {
		vocab += track.VocabCount
		grammar += track.GrammarCount
	}
	respond(w, 200, object{
		"version": a.cfg.Version, "catalog": object{"tracks_count": len(a.catalog.Tracks), "vocab_count": vocab, "grammar_count": grammar},
		"users_count": len(users), "users": users, "deepseek": keyInfo(key), "mastered_total": mastered, "blind_spot_total": blind, "attempts_total": attempts,
	})
}

type keyInput struct {
	Key string `json:"key"`
}

func (a *api) revealKey(w http.ResponseWriter, r *http.Request) {
	key, err := a.store.APIKey(r.Context())
	if err != nil {
		internalError(w)
		return
	}
	if key == "" {
		failCode(w, 404, "API_KEY_UNSET", "尚未配置 DeepSeek API Key")
		return
	}
	respond(w, 200, object{"api_key": key})
}

func (a *api) setKey(w http.ResponseWriter, r *http.Request) {
	var in keyInput
	if !readJSON(w, r, &in, false) {
		return
	}
	key := strings.TrimSpace(in.Key)
	if key == "" || len(key) > 4096 || strings.ContainsAny(key, "\r\n") {
		failCode(w, 400, "INVALID_KEY_INPUT", "请输入有效的 API Key")
		return
	}
	if err := a.store.SetAPIKey(r.Context(), key); err != nil {
		internalError(w)
		return
	}
	respond(w, 200, object{"configured": true, "masked_key": maskKey(key)})
}

var usernamePattern = regexp.MustCompile(`^[\p{L}\p{Nd}_.-]{1,32}$`)

func passwordHash(w http.ResponseWriter, password string) (string, bool) {
	if len(password) < 6 || len(password) > 72 {
		failCode(w, 400, "INVALID_PASSWORD", "密码需为 6–72 字节")
		return "", false
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		internalError(w)
		return "", false
	}
	return string(hash), true
}

func (a *api) createUser(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !readJSON(w, r, &in, false) {
		return
	}
	in.Username = strings.TrimSpace(in.Username)
	if !usernamePattern.MatchString(in.Username) {
		failCode(w, 400, "INVALID_USERNAME", "用户名需为 1–32 位字母、数字或 _ . -")
		return
	}
	hash, ok := passwordHash(w, in.Password)
	if !ok {
		return
	}
	u, err := a.store.CreateUser(r.Context(), in.Username, hash)
	if errors.Is(err, errDuplicate) {
		failCode(w, 409, "DUPLICATE_USER", "用户名已存在")
		return
	}
	if err != nil {
		internalError(w)
		return
	}
	respond(w, 201, u)
}

func (a *api) resetPassword(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !readJSON(w, r, &in, false) {
		return
	}
	hash, ok := passwordHash(w, in.Password)
	if !ok {
		return
	}
	writeChange(w, a.store.ResetPassword(r.Context(), pathID(r), hash), "USER_NOT_FOUND", "用户不存在")
}

func (a *api) deleteUser(w http.ResponseWriter, r *http.Request) {
	writeChange(w, a.store.DeleteUser(r.Context(), pathID(r)), "USER_NOT_FOUND", "用户不存在")
}
