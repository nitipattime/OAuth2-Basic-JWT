package store

import "sync"

// AppSession คือ session ของ user ฝั่ง System B หลัง login ผ่าน OAuth สำเร็จ
// เก็บ access_token ไว้เพื่อเอาไปเรียก System A API (เช่น /api/userinfo) แทน user ทีหลัง
type AppSession struct {
	UserID       string
	Email        string
	Name         string
	AccessToken  string
	RefreshToken string
}

type Store struct {
	mu           sync.RWMutex
	pendingState map[string]bool        // state ที่ส่งไปตอน /login รอ verify ตอน /callback
	sessions     map[string]*AppSession // session_id -> session ของ System B เอง
}

func New() *Store {
	return &Store{
		pendingState: make(map[string]bool),
		sessions:     make(map[string]*AppSession),
	}
}

// --- OAuth state (กัน CSRF ระหว่างขั้นตอน redirect) ---

func (s *Store) SaveState(state string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pendingState[state] = true
}

// ConsumeState เช็คแล้วลบทิ้งทันที (ใช้ได้ครั้งเดียว)
func (s *Store) ConsumeState(state string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	ok := s.pendingState[state]
	delete(s.pendingState, state)
	return ok
}

// --- App session (session ของ System B เองที่คุยกับ browser ของ user) ---

func (s *Store) CreateSession(sessionID string, sess *AppSession) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[sessionID] = sess
}

func (s *Store) GetSession(sessionID string) (*AppSession, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sess, ok := s.sessions[sessionID]
	return sess, ok
}

func (s *Store) DeleteSession(sessionID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, sessionID)
}
