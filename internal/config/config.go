package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config is env-driven runtime settings for the App Gateway.
type Config struct {
	ListenAddr          string
	DatabasePath        string
	CORSOrigins         string
	FlomorphicURL       string
	FlomorphicJWTSecret string
	HTTPTimeoutSec      int
	// HookAllowIP is the CIDR/IP list FloMorphic webhooks accept when an app is
	// open. Proxied calls arrive from the gateway, so this is the gateway's
	// address as FloMorphic sees it.
	HookAllowIP []string
}

// Load reads .env when present, then environment variables.
func Load() Config {
	_ = godotenv.Load()

	timeout := 20
	if v := strings.TrimSpace(os.Getenv("HTTP_TIMEOUT_SEC")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			timeout = n
		}
	}

	allow := splitCSV(os.Getenv("FLOMORPHIC_HOOK_ALLOW_IP"))
	if len(allow) == 0 {
		allow = []string{"127.0.0.1", "::1"}
	}

	return Config{
		ListenAddr:          envOr("LISTEN_ADDR", ":8095"),
		DatabasePath:        envOr("DATABASE_PATH", "data/apps.db"),
		CORSOrigins:         envOr("CORS_ORIGINS", "*"),
		FlomorphicURL:       strings.TrimRight(strings.TrimSpace(os.Getenv("FLOMORPHIC_URL")), "/"),
		FlomorphicJWTSecret: strings.TrimSpace(os.Getenv("FLOMORPHIC_JWT_SECRET")),
		HTTPTimeoutSec:      timeout,
		HookAllowIP:         allow,
	}
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func splitCSV(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}
