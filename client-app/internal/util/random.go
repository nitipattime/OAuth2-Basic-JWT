package util

import (
	"crypto/rand"
	"encoding/base64"
)

// GenerateRandomString สร้างสตริงสุ่มปลอดภัยเชิง crypto (ต้องใช้ crypto/rand ไม่ใช่ math/rand)
// ใช้ทำ state (กัน CSRF) และ session_id
func GenerateRandomString(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
