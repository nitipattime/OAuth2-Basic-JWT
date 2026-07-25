package handler

import "net/http"

// Logout: POST /api/logout
// ล้าง session ฝั่ง System B เท่านั้น (ไม่ได้ logout จาก System A ด้วย - นี่คือ "local logout")
// ถ้าอยาก logout ทุกที่พร้อมกัน (SLO - Single Logout) ต้องยิงบอก System A ด้วย ซึ่งซับซ้อนกว่านี้
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(appSessionCookie); err == nil {
		h.Store.DeleteSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:   appSessionCookie,
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
