package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"clientapp/internal/config"
	"clientapp/internal/oauthclient"
	"clientapp/internal/store"
)

const appSessionCookie = "app_session"

type Handler struct {
	Store *store.Store
	OAuth *oauthclient.Client
	Cfg   *config.Config
}

func New(s *store.Store, oauth *oauthclient.Client, cfg *config.Config) *Handler {
	return &Handler{Store: s, OAuth: oauth, Cfg: cfg}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// withCORS อนุญาต client-app-web (Vue3) เรียก API ของ backend ตัวเองพร้อม cookie
func (h *Handler) withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", h.Cfg.FrontendOrigin)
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

func (h *Handler) setAppSessionCookie(w http.ResponseWriter, sessionID string) {
	http.SetCookie(w, &http.Cookie{
		Name:     appSessionCookie,
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(24 * time.Hour),
		// Secure: true, // เปิดตอน deploy จริงด้วย HTTPS
	})
}

func (h *Handler) currentSession(r *http.Request) (*store.AppSession, bool) {
	c, err := r.Cookie(appSessionCookie)
	if err != nil {
		return nil, false
	}
	return h.Store.GetSession(c.Value)
}
