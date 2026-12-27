package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

type fixture struct {
	t       *testing.T
	cfg     Config
	catalog *Catalog
	store   *InMemoryStore
	handler http.Handler
}

func setup(t *testing.T) *fixture {
	f := &fixture{t: t, catalog: testCatalog(t), store: NewInMemoryStore(), cfg: Config{
		AdminUser: "operator", AdminPass: "test-password", JWTSecret: []byte("test secret"), Version: "0.1.0", AISlots: 1,
	}}
	f.handler = newHandler(f.cfg, f.store, f.catalog)
	return f
}

type result = map[string]any

func request(h http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	var b bytes.Buffer
	if body != nil {
		json.NewEncoder(&b).Encode(body)
	}
	r := httptest.NewRequest(method, "/api/"+path, &b)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func (f *fixture) call(method, path, token string, body any, status int) result {
	f.t.Helper()
	w := request(f.handler, method, path, token, body)
	var got result
	if w.Code != status || w.Header().Get("Content-Type") != "application/json; charset=utf-8" || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("X-Content-Type-Options") != "nosniff" || json.Unmarshal(w.Body.Bytes(), &got) != nil {
		f.t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body)
	}
	if status >= 400 && (got["error"] == nil || got["code"] == nil) {
		f.t.Fatal(got)
	}
	return got
}

func (f *fixture) admin() string {
	f.t.Helper()
	return f.call("POST", "admin/login", "", credentials{"operator", "test-password"}, 200)["token"].(string)
}

func (f *fixture) learner(name string) string {
	f.t.Helper()
	u, err := f.store.CreateUser(f.t.Context(), name, string(dummyPasswordHash))
	if err != nil {
		f.t.Fatal(err)
	}
	return (&api{cfg: f.cfg}).issue(claims{Role: "user", UID: u.ID, Subject: name, Expires: time.Now().Add(time.Hour).Unix()})
}

func check(t *testing.T, got result, want result) {
	t.Helper()
	for key, val := range want {
		if got[key] != val {
			t.Fatalf("%s = %v, want %v", key, got[key], val)
		}
	}
}

func TestHealthDemo(t *testing.T) {
	f := setup(t)
	h := f.call("GET", "health", "", nil, 200)
	check(t, h, result{"ok": true, "version": "0.1.0"})
	check(t, h["tracks"].([]any)[0].(result), result{"id": defaultTrack, "lang": "ja", "level": "jlpt-n1", "title": "日本語 · JLPT N1", "vocab_count": 2509., "grammar_count": 210., "kanji_reading_count": 2178., "kana_adverb_count": 181., "katakana_loan_count": 150.})
	demo := f.call("GET", "demo", "", nil, 200)
	items := demo["items"].([]any)
	if demo["track_id"] != defaultTrack || len(items) != 8 {
		t.Fatal(demo)
	}
	check(t, items[0].(result), result{"surface": "踏襲", "reading": "とうしゅう"})
}

func TestAccountLifecycle(t *testing.T) {
	f := setup(t)
	admin := f.admin()
	check(t, f.call("POST", "auth/register", "", nil, 404), result{"code": "ROUTE_NOT_FOUND"})
	f.call("GET", "auth/me", admin, nil, 401)
	for _, name := range []string{" ", "ab cd", "x\ny", strings.Repeat("文", 33), "user!"} {
		check(t, f.call("POST", "admin/users", admin, credentials{name, "abcdef"}, 400), result{"code": "INVALID_USERNAME"})
	}
	for _, password := range []string{"12345", strings.Repeat("字", 25)} {
		check(t, f.call("POST", "admin/users", admin, credentials{"u", password}, 400), result{"code": "INVALID_PASSWORD"})
	}
	u := f.call("POST", "admin/users", admin, credentials{"  Shin_学.1- ", "密码"}, 201)
	check(t, u, result{"id": 1., "username": "Shin_学.1-", "mastered_count": 0.})
	if len(u) != 6 {
		t.Fatal(u)
	}
	c := credentials{"shin_学.1-", "密码"}
	check(t, f.call("POST", "admin/users", admin, c, 409), result{"code": "DUPLICATE_USER"})
	login := f.call("POST", "auth/login", "", c, 200)
	token := login["token"].(string)
	f.call("GET", "admin/overview", token, nil, 401)
	me := f.call("GET", "auth/me", token, nil, 200)
	if len(me) != 2 || me["username"] != u["username"] {
		t.Fatal(me)
	}
	f.call("PUT", "admin/users/1/password", admin, object{"password": "updated"}, 200)
	check(t, f.call("GET", "auth/me", token, nil, 401), result{"code": "UNAUTHORIZED"})
	check(t, f.call("POST", "auth/login", "", c, 401), result{"code": "INVALID_CREDENTIALS"})
	c.Password = "updated"
	token = f.call("POST", "auth/login", "", c, 200)["token"].(string)
	f.call("DELETE", "admin/users/1", admin, nil, 200)
	check(t, f.call("GET", "auth/me", token, nil, 401), result{"code": "USER_DELETED"})
	check(t, f.call("DELETE", "admin/users/1", admin, nil, 404), result{"code": "USER_NOT_FOUND"})
	check(t, f.call("PUT", "admin/users/1/password", admin, c, 404), result{"code": "USER_NOT_FOUND"})
}

func TestReadingShoot(t *testing.T) {
	f := setup(t)
	token := f.learner("alice")
	get := func(path string) result { t.Helper(); return f.call("GET", "study/"+path, token, nil, 200) }
	queue := get("queue?mode=reading_shoot&trap=long_vowel&limit=1")
	card := queue["items"].([]any)[0].(result)
	check(t, card, result{"kind": "vocab", "grammar": nil})
	check(t, card["progress"].(result), result{"state": "unseen", "due": false})
	v := card["vocab"].(result)
	id := v["id"].(string)
	update := func(action, answer string) result {
		t.Helper()
		return f.call("POST", "study/attempt", token, object{"item_id": id, "action": action, "answer": answer}, 200)
	}
	check(t, f.call("POST", "study/attempt", token, object{"item_id": id, "action": "answer", "answer": "　"}, 400), result{"code": "EMPTY_ANSWER"})
	bad := update("answer", " タシュウzz ")
	check(t, bad, result{"correct": false, "submitted": "たしゅうzz", "expected": v["reading"]})
	check(t, bad["progress"].(result), result{"state": "blind_spot", "streak": 0., "wrong_count": 1., "due": false})
	d := get("dashboard?track=" + defaultTrack)
	check(t, d["stats"].(result), result{"kana_total": 331., "kana_adverb_total": 181., "blind_total": 1., "kanji_blind": 1., "attempts_total": 1., "blind_due": 0.})
	check(t, d["trap_blind_counts"].(result), result{"long_vowel": 1.})
	if get("queue?mode=blind_spots&due_only=1")["total_remaining"] != 0. || get("queue?mode=blind_spots")["total_remaining"] != 1. {
		t.Fatal("unexpected review count")
	}
	f.call("PUT", "study/note", token, object{"item_id": id, "note": "覚える"}, 200)
	for i, state := range []string{"blind_spot", "blind_spot", "mastered"} {
		good := update("answer", v["reading"].(string))
		check(t, good, result{"correct": true})
		check(t, good["progress"].(result), result{"state": state, "correct_count": float64(i + 1), "streak": float64(i + 1), "note": "覚える"})
	}
	check(t, get("dashboard")["stats"].(result), result{"attempts_total": 4., "mastered_total": 1., "blind_total": 0.})
	check(t, get("queue?mode=reading_shoot&trap=long_vowel"), result{"total_remaining": queue["total_remaining"].(float64) - 1})
	check(t, f.call("GET", "admin/overview", f.admin(), nil, 200), result{"attempts_total": 4., "mastered_total": 1., "blind_spot_total": 0., "users_count": 1.})
	check(t, update("reset", "")["progress"].(result), result{"state": "unseen", "note": "", "correct_count": 0.})
	check(t, get("queue"), result{"total_remaining": 2178.})
	check(t, update("master", v["reading"].(string))["progress"].(result), result{"state": "mastered", "correct_count": 1., "next_review_at": nil})
	check(t, get("queue"), result{"total_remaining": 2177.})
	check(t, get("queue?mode=rapid_screen&category=all"), result{"total_remaining": 2508.})
	check(t, f.call("GET", "study/dashboard", f.learner("bob"), nil, 200)["stats"].(result), result{"mastered_total": 0.})
}

func TestReferenceAndRapidScreen(t *testing.T) {
	f := setup(t)
	token := f.learner("learner")
	get := func(path string) result { t.Helper(); return f.call("GET", "study/"+path, token, nil, 200) }
	for category, total := range map[string]float64{"": 181, "all_kana": 331, "katakana_loan": 150, "all": 2509} {
		q := get("queue?mode=rapid_screen&limit=501&category=" + category)
		if q["total_remaining"] != total || len(q["items"].([]any)) != 100 {
			t.Fatal(category)
		}
	}
	grammar := get("grammar?group=" + url.QueryEscape("時間・局面") + "&q=STATED&state=unseen")
	if len(grammar["groups"].([]any)) == 0 {
		t.Fatal("missing groups")
	}
	id := grammar["items"].([]any)[0].(result)["grammar"].(result)["id"]
	note := strings.Repeat("あ", 500)
	check(t, f.call("PUT", "study/note", token, object{"item_id": id, "note": note + "い"}, 400), result{"code": "NOTE_TOO_LONG"})
	f.call("PUT", "study/note", token, object{"item_id": id, "note": note}, 200)
	check(t, get("grammar?state=seen"), result{"total": 1.})
	star := f.call("POST", "study/attempt", token, object{"item_id": id, "action": "blind", "star_only": true}, 200)
	check(t, star["progress"].(result), result{"wrong_count": 0., "state": "blind_spot", "note": note})
	check(t, get("grammar?state=blind_spot"), result{"total": 1.})
	check(t, get("queue?mode=blind_spots&kind=grammar&limit=500"), result{"total_remaining": 1.})
	check(t, get("queue?mode=blind_spots&kind=vocab"), result{"total_remaining": 0.})
	vocab := get("vocab?category=kanji_reading&trap=long_vowel&q=TOUSHUU")
	if vocab["total"].(float64) < 1 {
		t.Fatal(vocab)
	}
	if len(get("vocab?limit=201&offset=1")["items"].([]any)) != 200 {
		t.Fatal("limit")
	}
	v := get("vocab?category=kana_adverb&limit=1")["items"].([]any)[0].(result)["vocab"].(result)
	for _, action := range []string{"known", "blind", "blind"} {
		f.call("POST", "study/attempt", token, object{"item_id": v["id"], "action": action}, 200)
	}
	check(t, get("dashboard")["stats"].(result), result{"grammar_blind": 1., "kana_blind": 1., "kana_adverb_blind": 1., "attempts_total": 3.})
	page := get("queue?mode=blind_spots&limit=1&offset=1")
	check(t, page, result{"total_remaining": 2.})
	if items := page["items"].([]any); len(items) != 1 || items[0].(result)["kind"] != "grammar" {
		t.Fatal("expected starred grammar after the twice-missed word", page)
	}
	if len(get("queue?mode=blind_spots&offset=999999")["items"].([]any)) != 0 {
		t.Fatal("past-end blind spot offset")
	}
	alt := f.call("POST", "study/attempt", token, object{"item_id": "ja-n1-v-0353", "action": "answer", "answer": "イチモク", "auto_master": true}, 200)
	check(t, alt, result{"correct": true, "submitted": "いちもく", "expected": "ひとめ"})
	check(t, alt["progress"].(result), result{"state": "mastered"})
	check(t, f.call("POST", "study/attempt", token, object{"item_id": "missing"}, 404), result{"code": "ITEM_NOT_FOUND"})
	f.call("POST", "study/attempt", token, object{"item_id": id, "action": "answer", "answer": "x"}, 400)
	f.call("GET", "study/queue?mode=bad", token, nil, 400)
	f.call("GET", "study/dashboard?track=bad", token, nil, 404)
}
