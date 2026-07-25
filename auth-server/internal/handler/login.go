package handler

import (
	"encoding/json"
	"net/http"

	"authserver/internal/service"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Login: POST /api/login
// รับ email/password จากหน้า LoginView.vue -> เช็คกับ store -> สร้าง session cookie
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, ok := h.Store.GetUserByEmail(req.Email)
	// เดโม: เทียบ password ตรงๆ ของจริงต้อง hash ด้วย bcrypt แล้วใช้ bcrypt.CompareHashAndPassword
	if !ok || user.Password != req.Password {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	sessionID, err := service.GenerateRandomString(24)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	h.Store.CreateSession(sessionID, user.ID)
	h.setSessionCookie(w, sessionID)

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"user": map[string]string{"id": user.ID, "email": user.Email, "name": user.Name},
	})
}

// Session: GET /api/session
// ให้ frontend เช็คว่า user login ที่ System A อยู่แล้วรึยัง (ไม่ต้อง login ซ้ำถ้ามี session อยู่)
func (h *Handler) Session(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.currentUserID(r)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"logged_in": false})
		return
	}
	user, ok := h.Store.GetUserByID(userID)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"logged_in": false})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"logged_in": true,
		"user":      map[string]string{"id": user.ID, "email": user.Email, "name": user.Name},
	})
}
