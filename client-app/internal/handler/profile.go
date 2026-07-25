package handler

import "net/http"

// Me: GET /api/me
// เช็คว่า user login ที่ System B (client-app) อยู่รึเปล่า ใช้ตอนเปิดหน้าเว็บครั้งแรก
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	sess, ok := h.currentSession(r)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"logged_in": false})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"logged_in": true,
		"user":      map[string]string{"email": sess.Email, "name": sess.Name},
	})
}

// Profile: GET /api/profile
// ดึงข้อมูลโปรไฟล์แบบ "สด" จาก System A อีกครั้งโดยใช้ access_token ที่เก็บไว้
// (ในของจริงมักจะ cache ข้อมูลนี้ไว้ตอน callback แล้ว ไม่ต้องเรียกซ้ำทุกครั้ง แต่ตรงนี้ทำให้ดูว่า token ถูกใช้งานจริง)
func (h *Handler) Profile(w http.ResponseWriter, r *http.Request) {
	sess, ok := h.currentSession(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not logged in")
		return
	}

	userInfo, err := h.OAuth.FetchUserInfo(sess.AccessToken)
	if err != nil {
		// access_token อาจหมดอายุ (15 นาที) -> ของจริงควรลองใช้ refresh_token ขอ token ใหม่ตรงนี้อัตโนมัติ
		writeError(w, http.StatusUnauthorized, "access token expired or invalid, please login again")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"sub":   userInfo.Sub,
		"email": userInfo.Email,
		"name":  userInfo.Name,
	})
}
