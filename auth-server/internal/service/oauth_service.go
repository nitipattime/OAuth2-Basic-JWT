package service

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"

	"authserver/internal/jwtutil"
	"authserver/internal/model"
	"authserver/internal/store"
)

type OAuthService struct {
	store     *store.Store
	jwtSecret string
}

func New(s *store.Store, jwtSecret string) *OAuthService {
	return &OAuthService{store: s, jwtSecret: jwtSecret}
}

// GenerateRandomString สร้างสตริงสุ่มที่คาดเดาไม่ได้ ใช้ทำ state, code, refresh_token
// ต้องใช้ crypto/rand (ปลอดภัยเชิง crypto) ไม่ใช่ math/rand เด็ดขาด
func GenerateRandomString(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// ValidateClientRedirect เช็คว่า client_id มีจริง และ redirect_uri ตรงกับที่ลงทะเบียนไว้แบบ exact match
// *** ห้ามใช้ prefix match หรือ contains เด็ดขาด ไม่งั้นโดน open redirect attack ***
func (s *OAuthService) ValidateClientRedirect(clientID, redirectURI string) (*model.Client, error) {
	client, ok := s.store.GetClient(clientID)
	if !ok {
		return nil, errors.New("unknown client_id")
	}
	for _, uri := range client.RedirectURIs {
		if uri == redirectURI {
			return client, nil
		}
	}
	return nil, errors.New("redirect_uri not registered for this client")
}

// IssueAuthCode ออก authorization code อายุสั้น (1 นาที) หลัง user กด Allow
func (s *OAuthService) IssueAuthCode(userID, clientID, redirectURI, scope string) (string, error) {
	code, err := GenerateRandomString(24)
	if err != nil {
		return "", err
	}
	s.store.SaveAuthCode(&model.AuthCode{
		Code:        code,
		UserID:      userID,
		ClientID:    clientID,
		RedirectURI: redirectURI,
		Scope:       scope,
		ExpiresAt:   time.Now().Add(1 * time.Minute),
	})
	return code, nil
}

// issueJWTAccessToken สร้าง access_token เป็น JWT โดยฝังข้อมูล user ไว้ในตัวเอง
// เรียกใช้ทั้งตอน "แลก code ครั้งแรก" และตอน "refresh" (มี logic เหมือนกันเป๊ะ)
func (s *OAuthService) issueJWTAccessToken(user *model.User, clientID, scope string) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(15 * time.Minute) // อายุสั้นตั้งใจ เพื่อจำกัดความเสียหายถ้า token หลุด

	accessToken, err := jwtutil.Sign(jwtutil.Claims{
		Sub:      user.ID,
		Email:    user.Email,
		Name:     user.Name,
		ClientID: clientID,
		Scope:    scope,
		IssuedAt: now.Unix(),
		ExpireAt: expiresAt.Unix(),
	}, s.jwtSecret)
	if err != nil {
		return "", time.Time{}, err
	}
	return accessToken, expiresAt, nil
}

// ExchangeCodeForToken แลก authorization code เป็น access_token (JWT) + refresh_token (opaque)
// ต้องเช็คทุกอย่าง: code ยังไม่หมดอายุ, ยังไม่เคยถูกใช้, client_id/secret ถูกต้อง, redirect_uri ตรงกับตอนขอ code
func (s *OAuthService) ExchangeCodeForToken(code, clientID, clientSecret, redirectURI string) (*model.Token, error) {
	client, ok := s.store.GetClient(clientID)
	if !ok || client.ClientSecret != clientSecret {
		return nil, errors.New("invalid client credentials")
	}

	ac, ok := s.store.ConsumeAuthCode(code)
	if !ok {
		return nil, errors.New("invalid, expired, or already-used code")
	}
	if ac.ClientID != clientID || ac.RedirectURI != redirectURI {
		return nil, errors.New("code does not match client_id/redirect_uri")
	}

	user, ok := s.store.GetUserByID(ac.UserID)
	if !ok {
		return nil, errors.New("user not found")
	}

	accessToken, expiresAt, err := s.issueJWTAccessToken(user, clientID, ac.Scope)
	if err != nil {
		return nil, err
	}

	// refresh_token ยังเป็น opaque string เก็บใน store เหมือนเดิม (ต่างจาก access_token)
	// เพราะ refresh_token อายุยืนกว่ามาก ต้อง revoke ได้ทันทีถ้าจำเป็น
	refreshToken, err := GenerateRandomString(32)
	if err != nil {
		return nil, err
	}
	s.store.SaveRefreshToken(refreshToken, &store.RefreshRecord{
		UserID:   user.ID,
		ClientID: clientID,
		Scope:    ac.Scope,
	})

	return &model.Token{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		UserID:       user.ID,
		ClientID:     clientID,
		Scope:        ac.Scope,
		ExpiresAt:    expiresAt,
	}, nil
}

// RefreshAccessToken ออก access_token (JWT) ใหม่จาก refresh_token โดยไม่ต้อง login ใหม่
func (s *OAuthService) RefreshAccessToken(refreshToken, clientID, clientSecret string) (*model.Token, error) {
	client, ok := s.store.GetClient(clientID)
	if !ok || client.ClientSecret != clientSecret {
		return nil, errors.New("invalid client credentials")
	}

	rec, ok := s.store.GetRefreshToken(refreshToken)
	if !ok || rec.ClientID != clientID {
		return nil, errors.New("invalid refresh_token")
	}

	user, ok := s.store.GetUserByID(rec.UserID)
	if !ok {
		return nil, errors.New("user not found")
	}

	accessToken, expiresAt, err := s.issueJWTAccessToken(user, clientID, rec.Scope)
	if err != nil {
		return nil, err
	}

	return &model.Token{
		AccessToken:  accessToken,
		RefreshToken: refreshToken, // เดโม: ใช้ refresh_token เดิมต่อ (ของจริงหลายที่ทำ rotation ทุกครั้ง)
		UserID:       user.ID,
		ClientID:     clientID,
		Scope:        rec.Scope,
		ExpiresAt:    expiresAt,
	}, nil
}

// ValidateAccessToken ตรวจสอบ JWT แบบ stateless — เช็ค signature + วันหมดอายุเท่านั้น
// *** สังเกตว่าไม่มีการเรียก store เลยสักครั้ง! นี่คือความต่างสำคัญจาก opaque token เดิม ***
func (s *OAuthService) ValidateAccessToken(accessToken string) (*jwtutil.Claims, error) {
	return jwtutil.Verify(accessToken, s.jwtSecret)
}
