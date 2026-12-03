// Package config loads and validates the server configuration from the
// environment. All parsing and validation lives here so main stays a thin
// wiring layer and the rules can be unit-tested.
package config

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Config is the fully validated runtime configuration.
type Config struct {
	Bind     string
	Port     int
	DocsDir  string
	CacheTTL time.Duration
}

// Load reads the environment, applies defaults and validates the result.
func Load() (Config, error) {
	cfg := Config{
		Bind:    envOr("BIND", "0.0.0.0"),
		DocsDir: envOr("DOCS_DIR", "/root/Docs"),
	}

	port, err := parsePort(envOr("PORT", "2222"))
	if err != nil {
		return Config{}, fmt.Errorf("PORT: %w", err)
	}
	cfg.Port = port

	if ip := net.ParseIP(cfg.Bind); ip == nil {
		return Config{}, fmt.Errorf("BIND: %q bukan alamat IP yang valid", cfg.Bind)
	}

	ttl, err := time.ParseDuration(envOr("CACHE_TTL", "5s"))
	if err != nil || ttl <= 0 {
		return Config{}, fmt.Errorf("CACHE_TTL: %q harus durasi positif (mis. 5s)", os.Getenv("CACHE_TTL"))
	}
	cfg.CacheTTL = ttl

	abs, err := filepath.Abs(cfg.DocsDir)
	if err != nil {
		return Config{}, fmt.Errorf("DOCS_DIR: %w", err)
	}
	cfg.DocsDir = filepath.Clean(abs)
	return cfg, nil
}

// Addr returns the host:port pair passed to net/http.
func (c Config) Addr() string {
	return net.JoinHostPort(c.Bind, strconv.Itoa(c.Port))
}

func parsePort(raw string) (int, error) {
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > 65535 {
		return 0, fmt.Errorf("%q bukan port valid (1-65535)", raw)
	}
	return n, nil
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
