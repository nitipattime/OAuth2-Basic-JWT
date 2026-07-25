package main

import (
	"log"
	"net/http"

	"clientapp/internal/config"
	"clientapp/internal/handler"
	"clientapp/internal/oauthclient"
	"clientapp/internal/store"
)

func main() {
	cfg := config.Load()
	s := store.New()
	oauth := oauthclient.New(cfg.AuthServerAPI, cfg.ClientID, cfg.ClientSecret, cfg.RedirectURI)
	h := handler.New(s, oauth, cfg)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	log.Printf("🖥️  Client App (System B) running at http://localhost:%s", cfg.Port)
	log.Printf("   OAuth flow starts at: http://localhost:%s/login", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, mux))
}
