package handler

import "net/http"

// RegisterRoutes ผูกทุก endpoint เข้ากับ mux
// แบ่งเป็น 2 กลุ่มชัดเจน:
//   - /api/*   -> เรียกจาก browser (Vue3 frontend) ต้องมี CORS + cookie
//   - /oauth/* -> เรียกจาก backend อื่น (server-to-server) ไม่ต้องมี CORS
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	// เรียกจาก browser (auth-server-web)
	mux.HandleFunc("/api/login", h.withCORS(h.Login))
	mux.HandleFunc("/api/session", h.withCORS(h.Session))
	mux.HandleFunc("/api/client-info", h.withCORS(h.ClientInfo))
	mux.HandleFunc("/api/oauth/decision", h.withCORS(h.Decision))

	// เรียกจาก backend อื่น (client-app) แบบ server-to-server
	mux.HandleFunc("/oauth/token", h.Token)
	mux.HandleFunc("/api/userinfo", h.UserInfo)
}
