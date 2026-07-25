// Package jwtutil เขียน JWT (JSON Web Token) แบบ HS256 เองด้วย stdlib ล้วน
// ทำเองเพื่อให้เห็นโครงสร้างจริงข้างใน ของจริงส่วนใหญ่แนะนำให้ใช้ library
// ที่ผ่านการ audit แล้ว เช่น github.com/golang-jwt/jwt
package jwtutil

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// JWT หน้าตาจริงๆ คือ 3 ส่วนต่อกันด้วยจุด: header.payload.signature
// เช่น eyJhbGc...  .  eyJzdWIiOi...  .  6P2q...
// (header/payload คือ JSON ที่ base64url-encode ไว้ "อ่านได้" ไม่ได้เข้ารหัส แค่เข้ารหัสฐาน)
type header struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

// Claims คือข้อมูลที่ฝังอยู่ "ในตัว" token เอง — นี่คือหัวใจของความต่างจาก opaque token
// ใครก็ตามที่มี secret ตรวจสอบได้เองโดยไม่ต้อง query database
type Claims struct {
	Sub      string `json:"sub"` // user id
	Email    string `json:"email"`
	Name     string `json:"name"`
	ClientID string `json:"client_id"`
	Scope    string `json:"scope"`
	IssuedAt int64  `json:"iat"`
	ExpireAt int64  `json:"exp"`
}

func encode(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// Sign สร้าง JWT string จาก claims ที่ให้มา เซ็นด้วย HMAC-SHA256
func Sign(claims Claims, secret string) (string, error) {
	headerPart, err := encode(header{Alg: "HS256", Typ: "JWT"})
	if err != nil {
		return "", err
	}
	payloadPart, err := encode(claims)
	if err != nil {
		return "", err
	}

	unsigned := headerPart + "." + payloadPart

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(unsigned))
	signature := mac.Sum(nil)

	return unsigned + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

// Verify เช็ค signature ว่าไม่ถูกแก้ไข + เช็ควันหมดอายุ แล้วคืน claims กลับมา
// *** นี่คือจุดสำคัญ: ไม่มีการเรียก store/database เลยสักครั้ง ต่างจาก opaque token ที่ต้อง lookup ทุกครั้ง ***
func Verify(tokenString, secret string) (*Claims, error) {
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return nil, errors.New("malformed token")
	}

	unsigned := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(unsigned))
	expectedSig := mac.Sum(nil)

	actualSig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, errors.New("invalid signature encoding")
	}

	// ต้องใช้ hmac.Equal (constant-time comparison) ห้ามใช้ bytes.Equal หรือ ==
	// เทียบแบบปกติ (byte ต่อ byte แบบ short-circuit) จะเปิดช่องให้โดน timing attack
	// คือคนร้ายค่อยๆ เดา signature ทีละ byte จากเวลาที่ server ตอบกลับต่างกันเล็กน้อย
	if !hmac.Equal(expectedSig, actualSig) {
		return nil, errors.New("invalid signature")
	}

	payloadJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("invalid payload encoding")
	}

	var claims Claims
	if err := json.Unmarshal(payloadJSON, &claims); err != nil {
		return nil, errors.New("invalid claims")
	}

	if time.Now().Unix() > claims.ExpireAt {
		return nil, errors.New("token expired")
	}

	return &claims, nil
}
