package handler

import (
	"net/http"
	"net/url"

	"clientapp/internal/util"
)

// Login: GET /login
// นี่คือจุดที่ user กดปุ่ม "Login with System A" จากหน้า HomeView.vue
// (เป็นการ full-page redirect ธรรมดา ไม่ใช่ fetch/AJAX เพราะต้องพา user ไปเห็นหน้า login/consent ของ System A จริงๆ)
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	state, err := util.GenerateRandomString(24)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	h.Store.SaveState(state)

	q := url.Values{}
	q.Set("client_id", h.Cfg.ClientID)
	q.Set("redirect_uri", h.Cfg.RedirectURI)
	q.Set("response_type", "code")
	q.Set("scope", "profile")
	q.Set("state", state)

	authorizeURL := h.Cfg.AuthServerWebURL + "/authorize?" + q.Encode()
	http.Redirect(w, r, authorizeURL, http.StatusFound)
}
