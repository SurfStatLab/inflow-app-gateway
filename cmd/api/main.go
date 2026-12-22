package main

import (
	"log"

	"github.com/Inflowenger/inflow-app-gateway/internal/actions"
	"github.com/Inflowenger/inflow-app-gateway/internal/config"
	"github.com/Inflowenger/inflow-app-gateway/internal/flomorphic"
	"github.com/Inflowenger/inflow-app-gateway/internal/httpapi"
	"github.com/Inflowenger/inflow-app-gateway/internal/store"
)

func main() {
	cfg := config.Load()

	st, err := store.Open(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	flo := flomorphic.New(cfg.FlomorphicURL, cfg.FlomorphicJWTSecret, cfg.HTTPTimeoutSec)
	if flo != nil {
		log.Printf("FloMorphic client configured at %s", cfg.FlomorphicURL)
	} else {
		log.Printf("FloMorphic not configured — flow actions will return 503 until FLOMORPHIC_URL is set")
	}

	dispatcher := actions.New(flo, cfg.HTTPTimeoutSec)
	srv := httpapi.New(cfg, st, dispatcher)
	if err := srv.Listen(); err != nil {
		log.Fatalf("listen: %v", err)
	}
}
