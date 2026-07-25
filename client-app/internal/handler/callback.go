package handler

import (
	"net/http"

	"clientapp/internal/store"
	"clientapp/internal/util"
)

// Callback: GET /callback
// System A redirect กลับมาที่นี่หลัง user กด Allow (หรือ Deny) พร้อม ?code=...&state=...
func (h *Handler) Callback(w http.ResponseWriter, r *http.Request) {
	if errParam := r.URL.Query().Get("error"); errParam != "" {
		// user กด Deny ที่หน้า consent -> พากลับหน้าแรกพร้อมข้อความ
		http.Redirect(w, r, h.Cfg.FrontendURL+"/?error="+errParam, http.StatusFound)
		return
	}

	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")

	// ขั้นตอนสำคัญ: เช็ค state ว่าตรงกับที่เราส่งไปตอน /login มั้ย
	// ถ้าไม่เช็คตรงนี้ จะโดน CSRF: คนร้ายหลอกให้ user ยิง callback ด้วย code ของคนร้ายเอง
	if state == "" || !h.Store.ConsumeState(state) {
		writeError(w, http.StatusBadRequest, "invalid or missing state (possible CSRF)")
		return
	}
	if code == "" {
		writeError(w, http.StatusBadRequest, "missing code")
		return
	}

	// แลก code เป็น token แบบ server-to-server (client_secret ไม่เคยผ่าน browser)
	tokenResp, err := h.OAuth.ExchangeCodeForToken(code)
	if err != nil {
		writeError(w, http.StatusBadGateway, "token exchange failed: "+err.Error())
		return
	}

	// ใช้ access_token ไปขอข้อมูล user จาก System A ทันที
	userInfo, err := h.OAuth.FetchUserInfo(tokenResp.AccessToken)
	if err != nil {
		writeError(w, http.StatusBadGateway, "fetch userinfo failed: "+err.Error())
		return
	}

	sessionID, err := util.GenerateRandomString(24)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	h.Store.CreateSession(sessionID, &store.AppSession{
		UserID:       userInfo.Sub,
		Email:        userInfo.Email,
		Name:         userInfo.Name,
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
	})
	h.setAppSessionCookie(w, sessionID)

	// login สำเร็จ -> ส่ง user ไปที่หน้า dashboard ของ client-app-web (Vue3)
	http.Redirect(w, r, h.Cfg.FrontendURL+"/dashboard", http.StatusFound)
}
