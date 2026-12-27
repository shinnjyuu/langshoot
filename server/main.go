package main

import (
	"context"
	"crypto/rand"
	"errors"
	"log"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var Version = "0.1.0"

type Config struct {
	ListenAddr, DSN, AdminUser, AdminPass string
	JWTSecret                             []byte
	DeepSeekBaseURL, Version              string
	DevMemoryStore                        bool
	AISlots                               int
}

func env(name, fallback string) string {
	if s := os.Getenv(name); s != "" {
		return s
	}
	return fallback
}

func loadConfig() (Config, error) {
	cfg := Config{
		DevMemoryStore:  os.Getenv("DEV_MEMORY_STORE") == "1",
		AISlots:         defaultAISlots,
		ListenAddr:      env("LISTEN_ADDR", ":"+env("PORT", "8080")),
		DSN:             os.Getenv("MYSQL_DSN"),
		AdminUser:       os.Getenv("ADMIN_USER"),
		AdminPass:       os.Getenv("ADMIN_PASS"),
		JWTSecret:       []byte(os.Getenv("JWT_SECRET")),
		DeepSeekBaseURL: strings.TrimRight(env("DEEPSEEK_BASE_URL", "https://api.deepseek.com"), "/"),
		Version:         strings.TrimPrefix(env("APP_VERSION", Version), "v"),
	}
	if (!cfg.DevMemoryStore && strings.TrimSpace(cfg.DSN) == "") || strings.TrimSpace(cfg.AdminUser) == "" || strings.TrimSpace(cfg.AdminPass) == "" {
		return cfg, errors.New("ADMIN_USER and ADMIN_PASS are required, as is MYSQL_DSN outside DEV_MEMORY_STORE=1")
	}
	for _, secret := range []string{cfg.AdminPass, string(cfg.JWTSecret)} {
		switch strings.ToLower(strings.TrimSpace(secret)) {
		case "change-me", "change-me-random-secret", "change-me-db":
			return cfg, errors.New("replace example ADMIN_PASS and JWT_SECRET values")
		}
	}
	u, err := url.Parse(cfg.DeepSeekBaseURL)
	if err != nil || !validHost(u) || strings.Contains(cfg.DeepSeekBaseURL, "#") || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" ||
		(u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost"))) {
		return cfg, errors.New("DEEPSEEK_BASE_URL requires HTTPS or local HTTP")
	}
	if strings.TrimSpace(string(cfg.JWTSecret)) == "" {
		cfg.JWTSecret = make([]byte, 32)
		if _, err := rand.Read(cfg.JWTSecret); err != nil {
			return cfg, err
		}
		log.Print("WARNING: JWT_SECRET unset, using a random secret. Sessions expire on restart.")
	}
	return cfg, nil
}

var hostLabel = regexp.MustCompile(`(?i)^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

func validHost(u *url.URL) bool {
	if strings.HasSuffix(u.Host, ":") {
		return false
	}
	if port := u.Port(); port != "" {
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 {
			return false
		}
	}
	host := u.Hostname()
	if ip, err := netip.ParseAddr(host); err == nil {
		return ip.Zone() == "" && (ip.Is6() == strings.HasPrefix(u.Host, "["))
	}
	if strings.HasPrefix(u.Host, "[") || len(host) > 253 {
		return false
	}
	for _, label := range strings.Split(strings.TrimSuffix(host, "."), ".") {
		if !hostLabel.MatchString(label) {
			return false
		}
	}
	return true
}

func run() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	catalog, err := loadCatalog()
	if err != nil {
		return err
	}
	var store Store
	if cfg.DevMemoryStore {
		log.Print("WARNING: DEV_MEMORY_STORE is enabled. Data will be lost on restart.")
		store = NewInMemoryStore()
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		mysql, err := openMySQL(ctx, cfg.DSN)
		cancel()
		if err != nil {
			return err
		}
		defer mysql.db.Close()
		store = mysql
	}

	srv := http.Server{
		Addr: cfg.ListenAddr, Handler: newHandler(cfg, store, catalog),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       90 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	log.Printf("Langshoot v%s listening on %s", cfg.Version, srv.Addr)
	return srv.ListenAndServe()
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
