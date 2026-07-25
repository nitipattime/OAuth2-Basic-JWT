package handler

import (
	"encoding/json"
	"net/http"
	"net/url"
)

// ClientInfo: GET /api/client-info?client_id=xxx&redirect_uri=xxx
// ให้หน้า ConsentView.vue เอาไปแสดงว่า "client-app-demo ขอสิทธิ์เข้าถึงอะไรบ้าง"
func (h *Handler) ClientInfo(w http.ResponseWriter, r *http.Request) {
	clientID := r.URL.Query().Get("client_id")
	redirectURI := r.URL.Query().Get("redirect_uri")

	client, err := h.OAuth.ValidateClientRedirect(clientID, redirectURI)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"client_id": client.ClientID,
		"name":      client.Name,
		"scopes":    client.Scopes,
	})
}

type decisionRequest struct {
	ClientID    string `json:"client_id"`
	RedirectURI string `json:"redirect_uri"`
	State       string `json:"state"`
	Scope       string `json:"scope"`
	Approve     bool   `json:"approve"`
}

// Decision: POST /api/oauth/decision
// เรียกตอน user กด Allow หรือ Deny บนหน้า consent
// - Allow -> ออก authorization code แล้วบอก frontend ว่าให้ redirect ไปที่ไหนต่อ (กลับ System B)
// - Deny  -> บอก frontend ให้ redirect กลับ System B พร้อม error=access_denied
func (h *Handler) Decision(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID, ok := h.currentUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not logged in")
		return
	}

	var req decisionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if _, err := h.OAuth.ValidateClientRedirect(req.ClientID, req.RedirectURI); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if !req.Approve {
		redirectTo := req.RedirectURI + "?error=access_denied&state=" + url.QueryEscape(req.State)
		writeJSON(w, http.StatusOK, map[string]string{"redirect_to": redirectTo})
		return
	}

	code, err := h.OAuth.IssueAuthCode(userID, req.ClientID, req.RedirectURI, req.Scope)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not issue code")
		return
	}

	redirectTo := req.RedirectURI + "?code=" + url.QueryEscape(code) + "&state=" + url.QueryEscape(req.State)
	writeJSON(w, http.StatusOK, map[string]string{"redirect_to": redirectTo})
}
