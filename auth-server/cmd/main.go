package main

import (
	"log"
	"net/http"

	"authserver/internal/config"
	"authserver/internal/handler"
	"authserver/internal/service"
	"authserver/internal/store"
)

func main() {
	cfg := config.Load()
	s := store.New()
	oauth := service.New(s, cfg.JWTSecret)
	h := handler.New(s, oauth, cfg.FrontendOrigin)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	log.Printf("🔐 Auth Server (System A) running at http://localhost:%s", cfg.Port)
	log.Printf("   Seeded user: user@example.com / password123")
	log.Printf("   Access tokens issued as JWT (HS256)")
	if cfg.JWTSecret == "dev-only-secret-change-me-before-production" {
		log.Printf("   ⚠️  JWT_SECRET ยังใช้ค่า default ของ dev ห้ามใช้ค่านี้ตอน deploy จริงเด็ดขาด")
	}
	log.Fatal(http.ListenAndServe(":"+cfg.Port, mux))
}
