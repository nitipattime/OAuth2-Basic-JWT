package config

import "os"

type Config struct {
	Port           string
	FrontendOrigin string // Vue3 ของ auth-server-web เช่น http://localhost:5173 (ใช้ทำ CORS)
	JWTSecret      string // ใช้เซ็น/verify access_token (HS256) *** เปลี่ยนเป็นค่าสุ่มยาวๆ ก่อนขึ้น production เด็ดขาด ***
}

func Load() *Config {
	return &Config{
		Port:           getEnv("PORT", "9000"),
		FrontendOrigin: getEnv("FRONTEND_ORIGIN", "http://localhost:5173"),
		JWTSecret:      getEnv("JWT_SECRET", "dev-only-secret-change-me-before-production"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
