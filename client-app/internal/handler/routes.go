package handler

import "net/http"

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	// full-page redirect flow (ไม่ใช่ AJAX) - ไม่ต้องมี CORS
	mux.HandleFunc("/login", h.Login)
	mux.HandleFunc("/callback", h.Callback)

	// เรียกจาก client-app-web (Vue3) ผ่าน fetch - ต้องมี CORS + cookie
	mux.HandleFunc("/api/me", h.withCORS(h.Me))
	mux.HandleFunc("/api/profile", h.withCORS(h.Profile))
	mux.HandleFunc("/api/logout", h.withCORS(h.Logout))
}
