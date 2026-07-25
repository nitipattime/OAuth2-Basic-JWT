package store

import (
	"sync"
	"time"

	"authserver/internal/model"
)

// RefreshRecord คือข้อมูลที่ผูกกับ refresh_token หนึ่งตัว
// ต่างจาก access_token (ตอนนี้เป็น JWT) ตรงที่ refresh_token ยังเป็น opaque string ธรรมดา
// ต้องเก็บฝั่ง server เพื่อให้ "revoke" ได้ (เช่น ตอน logout หรือสงสัยว่าหลุด)
type RefreshRecord struct {
	UserID   string
	ClientID string
	Scope    string
}

// Store เป็น in-memory database แบบง่ายๆ (เดโมเท่านั้น)
// ของจริงต้องใช้ PostgreSQL/MySQL + Redis (สำหรับ code/refresh token ที่มี TTL)
type Store struct {
	mu            sync.RWMutex
	users         map[string]*model.User     // key: email
	clients       map[string]*model.Client   // key: client_id
	codes         map[string]*model.AuthCode // key: code
	refreshTokens map[string]*RefreshRecord  // key: refresh_token
	sessions      map[string]string          // key: session_id -> user_id (ใช้ตอน login ที่ auth-server เอง)
}

func New() *Store {
	s := &Store{
		users:         make(map[string]*model.User),
		clients:       make(map[string]*model.Client),
		codes:         make(map[string]*model.AuthCode),
		refreshTokens: make(map[string]*RefreshRecord),
		sessions:      make(map[string]string),
	}
	s.seed()
	return s
}

// seed ใส่ user และ client ตัวอย่างไว้ให้ทดสอบได้ทันที
func (s *Store) seed() {
	s.users["user@example.com"] = &model.User{
		ID:       "u_001",
		Email:    "user@example.com",
		Password: "password123", // เดโมเท่านั้น ห้ามทำแบบนี้ใน production
		Name:     "Demo User",
	}

	s.clients["client-app-demo"] = &model.Client{
		ClientID:     "client-app-demo",
		ClientSecret: "supersecret123",
		Name:         "Client App Demo (System B)",
		RedirectURIs: []string{"http://localhost:8000/callback"},
		Scopes:       []string{"profile"},
	}
}

// --- User ---

func (s *Store) GetUserByEmail(email string) (*model.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[email]
	return u, ok
}

func (s *Store) GetUserByID(id string) (*model.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, u := range s.users {
		if u.ID == id {
			return u, true
		}
	}
	return nil, false
}

// --- Client ---

func (s *Store) GetClient(clientID string) (*model.Client, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.clients[clientID]
	return c, ok
}

// --- Session (login session ฝั่ง auth-server เอง ไม่ใช่ token ของ System B) ---

func (s *Store) CreateSession(sessionID, userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[sessionID] = userID
}

func (s *Store) GetSession(sessionID string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	userID, ok := s.sessions[sessionID]
	return userID, ok
}

func (s *Store) DeleteSession(sessionID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, sessionID)
}

// --- Authorization Code ---

func (s *Store) SaveAuthCode(c *model.AuthCode) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.codes[c.Code] = c
}

// ConsumeAuthCode ดึง code มาใช้แล้ว "เผา" ทิ้งทันที (single-use)
// ป้องกัน replay attack ถ้ามีใครดัก code เดิมไปใช้ซ้ำ
func (s *Store) ConsumeAuthCode(code string) (*model.AuthCode, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.codes[code]
	if !ok || c.Used || time.Now().After(c.ExpiresAt) {
		return nil, false
	}
	c.Used = true
	return c, true
}

// --- Refresh Token ---
// สังเกตว่าไม่มี "access token" store แล้ว เพราะตอนนี้ access_token เป็น JWT
// ตรวจสอบตัวเองได้ (verify signature + exp) ไม่ต้อง lookup ฝั่ง server เลย

func (s *Store) SaveRefreshToken(token string, rec *RefreshRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshTokens[token] = rec
}

func (s *Store) GetRefreshToken(token string) (*RefreshRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rec, ok := s.refreshTokens[token]
	return rec, ok
}

// DeleteRefreshToken ใช้ตอน logout หรือ revoke — refresh_token เท่านั้นที่ revoke ได้ทันที
// (access_token เดิมที่ยังไม่หมดอายุจะยังใช้ได้จนกว่าจะหมดอายุเอง นี่คือ trade-off ของ JWT)
func (s *Store) DeleteRefreshToken(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.refreshTokens, token)
}
