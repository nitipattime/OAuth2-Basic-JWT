package handler

import (
	"net/http"
	"strings"
)

// UserInfo: GET /api/userinfo
// System B แนบ "Authorization: Bearer <access_token>" มาด้วย -> เราตรวจสอบแล้วคืนข้อมูล user (ตาม scope)
// นี่คือจุดที่ token ถูก "ใช้งานจริง" หลังจากแลกมาแล้ว
func (h *Handler) UserInfo(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		writeError(w, http.StatusUnauthorized, "missing or invalid Authorization header")
		return
	}
	accessToken := strings.TrimPrefix(authHeader, "Bearer ")

	claims, err := h.OAuth.ValidateAccessToken(accessToken)
	if err != nil {
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}

	// สังเกตว่าไม่มีการ query h.Store เลย! ข้อมูลทั้งหมดมาจากใน JWT ตรงๆ (stateless)
	// ข้อควรระวัง: ถ้า user เปลี่ยนชื่อ/อีเมลหลัง token ถูกออกไปแล้ว ข้อมูลตรงนี้จะยัง "เก่า"
	// จนกว่า token จะหมดอายุ (15 นาที) แล้วไป refresh ใหม่ — คือ trade-off ของความเป็น stateless
	writeJSON(w, http.StatusOK, map[string]string{
		"sub":   claims.Sub,
		"email": claims.Email,
		"name":  claims.Name,
	})
}
