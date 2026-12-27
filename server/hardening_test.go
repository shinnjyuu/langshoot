package main

import (
	"bytes"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestDeploymentConfig(t *testing.T) {
	for _, k := range []string{"ADMIN_USER", "ADMIN_PASS", "PORT", "LISTEN_ADDR", "JWT_SECRET", "MYSQL_DSN", "DEV_MEMORY_STORE", "APP_VERSION", "DEEPSEEK_BASE_URL"} {
		t.Setenv(k, "")
	}
	reject := func() {
		t.Helper()
		if _, err := loadConfig(); err == nil {
			t.Fatal("accepted invalid config")
		}
	}
	reject()
	t.Setenv("DEV_MEMORY_STORE", "1")
	t.Setenv("ADMIN_PASS", "test-password")
	reject()
	t.Setenv("ADMIN_USER", "admin")
	t.Setenv("ADMIN_PASS", " ")
	reject()
	t.Setenv("ADMIN_PASS", "test-password")
	cfg, err := loadConfig()
	if err != nil || !cfg.DevMemoryStore || len(cfg.JWTSecret) != 32 || cfg.Version != strings.TrimPrefix(Version, "v") || cfg.ListenAddr != ":8080" || cfg.DeepSeekBaseURL != "https://api.deepseek.com" || cfg.AISlots != 8 {
		t.Fatal(err)
	}
	t.Setenv("DEV_MEMORY_STORE", "true")
	reject()
	t.Setenv("MYSQL_DSN", "test")
	t.Setenv("PORT", "9999")
	t.Setenv("JWT_SECRET", "test-only")
	t.Setenv("APP_VERSION", "v1.2.3")
	cfg, err = loadConfig()
	if err != nil || cfg.ListenAddr != ":9999" || cfg.Version != "1.2.3" || cfg.DevMemoryStore {
		t.Fatal(err)
	}
	t.Setenv("LISTEN_ADDR", "localhost:9876")
	for _, key := range []string{"ADMIN_PASS", "JWT_SECRET"} {
		t.Run(key, func(t *testing.T) {
			for _, s := range []string{"change-me", " Change-Me-Random-Secret ", "change-me-db"} {
				t.Setenv(key, s)
				if _, err := loadConfig(); err == nil {
					t.Fatal(s)
				}
			}
		})
	}
	for _, s := range []string{"https://", "http://localhost.test", "http://127.0.0.2", "http://localhost@example.com", "https://example.com?a", "https://example.com#", "https://:8888", "https://bad..host", "https://-bad", "ftp://localhost", "https://example.com:65536", "//localhost", "http://[localhost]"} {
		t.Setenv("DEEPSEEK_BASE_URL", s)
		if _, err := loadConfig(); err == nil {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"http://localhost:9999/v1/", "http://127.0.0.1:1234", "https://my.test/v1///"} {
		t.Setenv("DEEPSEEK_BASE_URL", s)
		if cfg, err := loadConfig(); err != nil || cfg.DeepSeekBaseURL != strings.TrimRight(s, "/") || cfg.ListenAddr != "localhost:9876" {
			t.Fatal(s, err)
		}
	}
}

func TestLoginThrottle(t *testing.T) {
	f := setup(t)
	check(t, f.call("POST", "auth/login", "", credentials{"unknown", "wrong"}, 401), result{"code": "INVALID_CREDENTIALS"})
	for range 9 {
		check(t, f.call("POST", "admin/login", "", credentials{"wrong", "wrong"}, 401), result{"code": "INVALID_ADMIN_CREDENTIALS"})
	}
	for _, path := range []string{"admin/login", "auth/login"} {
		check(t, f.call("POST", path, "", credentials{"operator", "test-password"}, 429), result{"code": "LOGIN_RATE_LIMITED"})
	}
	r := httptest.NewRequest("POST", "/api/admin/login", strings.NewReader(`{"username":"operator","password":"test-password"}`))
	r.Header.Set("X-Forwarded-For", "1.1.1.1")
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	if w.Code != 429 {
		t.Fatal(w.Code)
	}
	r.RemoteAddr = "192.0.2.2:1234"
	r.Body = httptest.NewRequest("POST", "/", strings.NewReader(`{"username":"operator","password":"test-password"}`)).Body
	w = httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}

func TestInvalidJWTAndRequests(t *testing.T) {
	f := setup(t)
	token := f.learner("student")
	expired := (&api{cfg: f.cfg}).issue(claims{Role: "user", UID: 1, Expires: time.Now().Unix()})
	for _, bad := range []string{"", expired, token + "x", "a.b.c", strings.Replace(token, ".", "x.", 1)} {
		check(t, f.call("GET", "auth/me", bad, nil, 401), result{"code": "UNAUTHORIZED"})
	}
	for _, body := range []string{"null", "{}{}", "[]", strings.Repeat(" ", 65536) + "{}"} {
		w := httptest.NewRecorder()
		f.handler.ServeHTTP(w, httptest.NewRequest("POST", "/api/admin/login", strings.NewReader(body)))
		if w.Code != 400 || !strings.Contains(w.Body.String(), "BAD_JSON") {
			t.Fatal(w.Code, w.Body)
		}
	}
	f.call("GET", "admin//overview", token, nil, 404)
}

func TestSPA(t *testing.T) {
	f := setup(t)
	for _, path := range []string{"/", "/console", "/app", "/app/"} {
		w := httptest.NewRecorder()
		f.handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || w.Header().Get("Cache-Control") != "no-cache" || w.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") {
			t.Fatal(path, w.Header())
		}
		if index, err := web.ReadFile("webdist/index.html"); err == nil && !bytes.Equal(index, w.Body.Bytes()) {
			t.Fatal("incorrect SPA fallback")
		}
	}
	for _, path := range []string{"/assets/missing", "/bad.js", "/bad.css", "/bad.svg", "/bad.png", "/bad.map", "/.gitkeep"} {
		w := httptest.NewRecorder()
		f.handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 404 {
			t.Fatal(path, w.Code)
		}
	}
	files := fstest.MapFS{"webdist/assets/index-123.js": {Data: []byte("script")}, "webdist/favicon.svg": {Data: []byte("icon")}}
	for path, cache := range map[string]string{"/assets/index-123.js": "public, max-age=31536000, immutable", "/favicon.svg": "no-cache"} {
		w := httptest.NewRecorder()
		serveSPA(files, w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || w.Header().Get("Cache-Control") != cache || !bytes.Equal(w.Body.Bytes(), files["webdist"+path].Data) {
			t.Fatal(path, w.Header())
		}
	}
}

func TestEmbeddedFrontend(t *testing.T) {
	f := setup(t)
	index, err := web.ReadFile("webdist/index.html")
	if err != nil || !bytes.Contains(index, []byte("Langshoot")) {
		t.Fatal("build the frontend with npm run build in web/ before running the integration tests")
	}
	verify := func(name, cache string) {
		t.Helper()
		want, err := web.ReadFile("webdist/" + name)
		if err != nil || len(want) == 0 {
			t.Fatal("missing embedded file", name, err)
		}
		w := httptest.NewRecorder()
		f.handler.ServeHTTP(w, httptest.NewRequest("GET", "/"+name, nil))
		if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), want) || w.Header().Get("Cache-Control") != cache || w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatal(name, w.Code, w.Header())
		}
	}
	for _, name := range []string{"favicon.ico", "favicon.svg", "icon-192.png", "icon-512.png", "apple-touch-icon.png", "logo-mark.svg"} {
		verify(name, "no-cache")
	}
	assets, err := web.ReadDir("webdist/assets")
	if err != nil {
		t.Fatal(err)
	}
	for _, ext := range []string{".js", ".css"} {
		found := false
		for _, asset := range assets {
			name := "assets/" + asset.Name()
			if strings.HasSuffix(name, ext) && bytes.Contains(index, []byte("/"+name)) {
				verify(name, "public, max-age=31536000, immutable")
				found = true
			}
		}
		if !found {
			t.Fatal("missing bundled asset", ext)
		}
	}
}
