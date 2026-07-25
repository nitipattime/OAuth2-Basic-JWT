package handler

import (
	"net/http"
	"time"

	"authserver/internal/model"
)

// Token: POST /oauth/token
// นี่คือ endpoint ที่ System B (client-app) backend เรียกหา System A โดยตรง (server-to-server)
// ไม่ผ่าน browser แล้ว เพราะงั้นไม่ต้องมี CORS และไม่ต้องแนบ session cookie
// รับแบบ application/x-www-form-urlencoded ตามมาตรฐาน RFC 6749
func (h *Handler) Token(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if err := r.ParseForm(); err != nil {
		writeError(w, http.StatusBadRequest, "invalid form body")
		return
	}

	grantType := r.FormValue("grant_type")
	clientID := r.FormValue("client_id")
	clientSecret := r.FormValue("client_secret")

	switch grantType {
	case "authorization_code":
		code := r.FormValue("code")
		redirectURI := r.FormValue("redirect_uri")

		token, err := h.OAuth.ExchangeCodeForToken(code, clientID, clientSecret, redirectURI)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondToken(w, token)

	case "refresh_token":
		refreshToken := r.FormValue("refresh_token")

		token, err := h.OAuth.RefreshAccessToken(refreshToken, clientID, clientSecret)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondToken(w, token)

	default:
		writeError(w, http.StatusBadRequest, "unsupported grant_type")
	}
}

// respondToken ตอบกลับตามฟอร์แมตมาตรฐานของ OAuth2 token response (RFC 6749 section 5.1)
func respondToken(w http.ResponseWriter, t *model.Token) {
	expiresIn := int(time.Until(t.ExpiresAt).Seconds())
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token":  t.AccessToken,
		"refresh_token": t.RefreshToken,
		"token_type":    "Bearer",
		"expires_in":    expiresIn,
		"scope":         t.Scope,
	})
}
