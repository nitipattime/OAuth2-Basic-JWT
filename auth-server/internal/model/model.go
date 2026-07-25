package model

import "time"

// User คือคนที่ login เข้ามาใน System A (Authorization Server)
type User struct {
	ID       string
	Email    string
	Password string // เดโมเท่านั้น! ของจริงต้อง hash ด้วย bcrypt/argon2 ห้ามเก็บ plain text เด็ดขาด
	Name     string
}

// Client คือ "ระบบภายนอก" ที่ลงทะเบียนไว้กับเรา เช่น System B (client-app)
// เทียบง่ายๆ: เหมือนร้านค้าที่ขอ "ใบอนุญาตเชื่อมต่อ" กับกรมการปกครอง
type Client struct {
	ClientID     string
	ClientSecret string
	Name         string
	RedirectURIs []string // ต้อง exact match เท่านั้น กัน open redirect attack
	Scopes       []string
}

// AuthCode คือ "code" ชั่วคราวที่ใช้ครั้งเดียวแล้วทิ้ง (single-use)
// อายุสั้นมาก (นาทีเดียว) เพราะเป็นแค่ตัวกลางไปแลก token จริง
type AuthCode struct {
	Code        string
	UserID      string
	ClientID    string
	RedirectURI string
	Scope       string
	ExpiresAt   time.Time
	Used        bool
}

// Token คือ "รูปแบบคำตอบ" ที่ส่งกลับไปตอนแลก code/refresh สำเร็จ
// AccessToken ตอนนี้เป็น JWT (self-contained, verify เองได้ไม่ต้องเก็บใน store)
// RefreshToken ยังเป็น opaque string ที่ถูกเก็บไว้ใน store (ดู store.RefreshRecord) เพื่อให้ revoke ได้
type Token struct {
	AccessToken  string
	RefreshToken string
	UserID       string
	ClientID     string
	Scope        string
	ExpiresAt    time.Time
}
