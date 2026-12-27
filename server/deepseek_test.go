package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const sampleInsight = `{"headline":"長音","points":[{"label":"踏","detail":"トウ"}],"examples":[{"jp":"踏襲","reading":"とうしゅう","translation":"follow"}]}`
const testKey = "sk-1234secretvalueabcd"

func (f *fixture) mock(handler http.HandlerFunc) {
	server := httptest.NewServer(handler)
	f.t.Cleanup(server.Close)
	f.cfg.DeepSeekBaseURL = server.URL
	f.handler = newHandler(f.cfg, f.store, f.catalog)
}

func reply(w http.ResponseWriter, content string) {
	json.NewEncoder(w).Encode(object{"choices": []object{{"message": object{"content": content}}}})
}

func TestDeepSeek(t *testing.T) {
	f := setup(t)
	var calls atomic.Int32
	f.mock(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Model       string
			Temperature float64
			Thinking    struct{ Type string }
			Format      struct{ Type string } `json:"response_format"`
			MaxTokens   int                   `json:"max_tokens"`
			Messages    []struct{ Role, Content string }
		}
		if r.URL.Path != "/chat/completions" || r.Method != "POST" || r.Header.Get("Authorization") != "Bearer "+testKey || json.NewDecoder(r.Body).Decode(&body) != nil || body.Model != "deepseek-flash" || body.Thinking.Type != "disabled" {
			t.Error("bad upstream request")
			w.WriteHeader(400)
			return
		}
		if body.MaxTokens != 0 {
			if body.MaxTokens != 4 || len(body.Messages) != 1 || body.Messages[0].Content != "ping" || body.Messages[0].Role != "user" {
				t.Error("bad probe")
			}
			io.WriteString(w, `{"id":"ok"}`)
			return
		}
		calls.Add(1)
		if len(body.Messages) != 2 || body.Format.Type != "json_object" || body.Messages[0].Role != "system" || !strings.Contains(body.Messages[1].Content, "たしゅう") {
			t.Error("bad messages")
			w.WriteHeader(400)
			return
		}
		temp := 0.3
		if strings.Contains(body.Messages[0].Content, "JRPG") {
			temp = 0.6
		}
		if body.Temperature != temp {
			t.Error(body.Temperature)
		}
		reply(w, sampleInsight)
	})
	admin, token := f.admin(), f.learner("alice")
	in := assistInput{ItemID: f.catalog.Tracks[0].demo()[0].ID, Mode: "kanji_chain", WrongAnswer: "たしゅう"}
	check(t, f.call("GET", "admin/deepseek-key", admin, nil, 404), result{"code": "API_KEY_UNSET"})
	check(t, f.call("POST", "admin/deepseek-test", admin, nil, 400), result{"code": "API_KEY_UNSET", "ok": false})
	check(t, f.call("POST", "ai/assist", token, in, 400), result{"code": "API_KEY_UNSET"})
	check(t, f.call("PUT", "admin/deepseek-key", admin, keyInput{"  "}, 400), result{"code": "INVALID_KEY_INPUT"})
	check(t, f.call("PUT", "admin/deepseek-key", admin, keyInput{" " + testKey + " "}, 200), result{"configured": true, "masked_key": "sk-1234••••••••abcd"})
	check(t, f.call("GET", "admin/deepseek-key", admin, nil, 200), result{"api_key": testKey})
	check(t, f.call("GET", "admin/overview", admin, nil, 200)["deepseek"].(result), result{"model": "deepseek-flash", "configured": true, "masked_key": "sk-1234••••••••abcd"})
	f.call("GET", "admin/deepseek-key", token, nil, 401)
	check(t, f.call("POST", "admin/deepseek-test", admin, nil, 200), result{"ok": true, "code": "OK", "status_code": 200.})
	assist := func(user string, cached bool, n int32) {
		t.Helper()
		got := f.call("POST", "ai/assist", user, in, 200)
		check(t, got, result{"cached": cached, "model": "deepseek-flash", "mode": in.Mode})
		if got["insight"].(result)["headline"] != "長音" || calls.Load() != n {
			t.Fatal(got, calls.Load())
		}
	}
	assist(token, false, 1)
	in.Locale = "zh"
	assist(token, true, 1)
	in.Refresh = true
	assist(token, false, 2)
	in.Refresh = false
	assist(f.learner("bob"), false, 3)
	in.Locale = "ja"
	assist(token, false, 4)
	in.Mode = "nuance"
	assist(token, false, 5)
	in.Mode = "acg_examples"
	in.Locale = "en"
	in.ItemID = "ja-n1-g-001"
	assist(token, false, 6)
	in.Locale = "fr"
	check(t, f.call("POST", "ai/assist", token, in, 400), result{"code": "INVALID_LOCALE"})
	in.Mode = "bad"
	check(t, f.call("POST", "ai/assist", token, in, 400), result{"code": "INVALID_MODE"})
	in.ItemID = "absent"
	f.call("POST", "ai/assist", token, in, 404)
}

func TestUpstreamFailures(t *testing.T) {
	f := setup(t)
	admin, token := f.admin(), f.learner("alice")
	f.call("PUT", "admin/deepseek-key", admin, keyInput{testKey}, 200)
	in := assistInput{ItemID: "ja-n1-v-0001", Mode: "nuance"}
	for _, tc := range []struct {
		status     int
		body, code string
	}{
		{200, "<html>", "BAD_FORMAT"}, {200, "{}", "BAD_FORMAT"}, {200, strings.Repeat("a", 2<<20+1), "UPSTREAM_ERROR"},
		{401, testKey, "INVALID_KEY"}, {403, testKey, "INVALID_KEY"}, {500, testKey, "UPSTREAM_ERROR"}, {302, testKey, "UPSTREAM_ERROR"},
	} {
		f.mock(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Location", "/must-not-follow")
			if r.URL.Path != "/chat/completions" {
				t.Error("followed redirect")
			}
			w.WriteHeader(tc.status)
			io.WriteString(w, tc.body)
		})
		check(t, f.call("POST", "admin/deepseek-test", admin, keyInput{testKey}, 200), result{"ok": false, "code": tc.code})
		got := f.call("POST", "ai/assist", token, in, 502)
		check(t, got, result{"code": tc.code})
		if strings.Contains(got["error"].(string), testKey) {
			t.Fatal("credential leaked")
		}
	}
	for _, bad := range []string{"not json", sampleInsight + "{}", `{"headline":"x"}`, strings.Replace(sampleInsight, "長音", " ", 1), strings.Replace(sampleInsight, "トウ", testKey, 1), strings.Replace(sampleInsight, "トウ", `\u0073k-1234secretvalueabcd`, 1), strings.Replace(sampleInsight, "長音", strings.Repeat("x", 33000), 1), strings.Replace(sampleInsight, `"headline"`, `"other":1,"headline"`, 1)} {
		f.mock(func(w http.ResponseWriter, r *http.Request) { reply(w, bad) })
		check(t, f.call("POST", "ai/assist", token, in, 502), result{"code": "BAD_FORMAT"})
	}
	if _, err := f.store.GetAINote(t.Context(), 1, in.ItemID, "nuance:zh"); err != errNotFound {
		t.Fatal("cached invalid response")
	}
}

func TestInsightLimits(t *testing.T) {
	for _, tc := range []struct {
		points, examples int
		valid            bool
	}{
		{8, 6, true}, {9, 6, false}, {8, 7, false},
	} {
		points := make([]object, tc.points)
		examples := make([]object, tc.examples)
		for i := range points {
			points[i] = object{"label": "tag", "detail": "text"}
		}
		for i := range examples {
			examples[i] = object{"jp": "一目", "reading": "ひとめ", "translation": "at a glance"}
		}
		raw, err := json.Marshal(object{"headline": "ok", "points": points, "examples": examples})
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := parseInsight(string(raw), testKey); ok != tc.valid {
			t.Fatal(tc)
		}
	}
}

func TestBusyAndRevokedDuringAssist(t *testing.T) {
	f := setup(t)
	token := f.learner("alice")
	if err := f.store.SetAPIKey(t.Context(), testKey); err != nil {
		t.Fatal(err)
	}
	started, release := make(chan struct{}, 1), make(chan struct{})
	f.mock(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-release
		reply(w, sampleInsight)
	})
	t.Cleanup(func() { close(release) })
	in := assistInput{ItemID: "ja-n1-v-0001", Mode: "nuance"}
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- request(f.handler, "POST", "ai/assist", token, in) }()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("mock never called")
	}
	check(t, f.call("POST", "ai/assist", token, in, 429), result{"code": "AI_BUSY"})
	if err := f.store.ResetPassword(t.Context(), 1, "replaced"); err != nil {
		t.Fatal(err)
	}
	release <- struct{}{}
	if w := <-done; w.Code != 401 {
		t.Fatal(w.Code, w.Body)
	}
}
