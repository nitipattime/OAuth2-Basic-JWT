package oauthclient

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        string `json:"scope"`
}

type UserInfoResponse struct {
	Sub   string `json:"sub"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

type Client struct {
	AuthServerAPI string // เช่น http://localhost:9000
	ClientID      string
	ClientSecret  string
	RedirectURI   string
	httpClient    *http.Client
}

func New(authServerAPI, clientID, clientSecret, redirectURI string) *Client {
	return &Client{
		AuthServerAPI: authServerAPI,
		ClientID:      clientID,
		ClientSecret:  clientSecret,
		RedirectURI:   redirectURI,
		httpClient:    &http.Client{Timeout: 10 * time.Second},
	}
}

// ExchangeCodeForToken เรียก POST {AuthServerAPI}/oauth/token แบบ server-to-server
// นี่คือขั้นตอนสำคัญที่สุดของ Authorization Code flow: เอา code (ที่ได้จาก redirect) มาแลกเป็น token จริง
// client_secret ถูกส่งจาก backend ตรงนี้เท่านั้น ไม่เคยหลุดไปถึง browser ของ user
func (c *Client) ExchangeCodeForToken(code string) (*TokenResponse, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", c.RedirectURI)
	form.Set("client_id", c.ClientID)
	form.Set("client_secret", c.ClientSecret)

	resp, err := c.httpClient.PostForm(c.AuthServerAPI+"/oauth/token", form)
	if err != nil {
		return nil, fmt.Errorf("call token endpoint failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("token exchange rejected by auth server")
	}

	var tr TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return nil, fmt.Errorf("decode token response failed: %w", err)
	}
	return &tr, nil
}

// FetchUserInfo เรียก GET {AuthServerAPI}/api/userinfo พร้อมแนบ access_token
// ใช้ token ที่ได้มา "ใช้งานจริง" แทน user เพื่อขอข้อมูลโปรไฟล์
func (c *Client) FetchUserInfo(accessToken string) (*UserInfoResponse, error) {
	req, err := http.NewRequest(http.MethodGet, c.AuthServerAPI+"/api/userinfo", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call userinfo endpoint failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("access_token invalid or expired")
	}

	var ui UserInfoResponse
	if err := json.NewDecoder(resp.Body).Decode(&ui); err != nil {
		return nil, fmt.Errorf("decode userinfo response failed: %w", err)
	}
	return &ui, nil
}
