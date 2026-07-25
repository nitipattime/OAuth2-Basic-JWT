package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"authserver/internal/service"
	"authserver/internal/store"
)

const sessionCookieName = "auth_session"

type Handler struct {
	Store          *store.Store
	OAuth          *service.OAuthService
	FrontendOrigin string
}

func New(s *store.Store, oauth *service.OAuthService, frontendOrigin string) *Handler {
	return &Handler{Store: s, OAuth: oauth, FrontendOrigin: frontendOrigin}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// withCORS อนุญาตให้ Vue3 frontend (คนละ origin/port) เรียก API พร้อมแนบ cookie ได้
// สำคัญ: Access-Control-Allow-Origin ต้องระบุ origin ตรงๆ (ห้ามใช้ "*") ตอนใช้ credentials
func (h *Handler) withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", h.FrontendOrigin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func (h *Handler) setSessionCookie(w http.ResponseWriter, sessionID string) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,                 // JS อ่านไม่ได้ กัน XSS ขโมย cookie
		SameSite: http.SameSiteLaxMode, // กัน CSRF บางส่วน
		Expires:  time.Now().Add(24 * time.Hour),
		// Secure: true, // เปิดตอน deploy จริงด้วย HTTPS
	})
}

func (h *Handler) currentUserID(r *http.Request) (string, bool) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil {
		return "", false
	}
	return h.Store.GetSession(c.Value)
}
