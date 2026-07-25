package config

import "os"

type Config struct {
	Port             string
	ClientID         string
	ClientSecret     string
	RedirectURI      string // callback URL ของ client-app เอง เช่น http://localhost:8000/callback
	AuthServerAPI    string // backend ของ System A เช่น http://localhost:9000 (เรียกแบบ server-to-server)
	AuthServerWebURL string // frontend ของ System A เช่น http://localhost:5173 (redirect browser ไปที่นี่)
	FrontendOrigin   string // Vue3 ของ client-app-web เช่น http://localhost:5174 (ใช้ทำ CORS)
	FrontendURL      string // ใช้ redirect กลับหลัง login สำเร็จ
}

func Load() *Config {
	return &Config{
		Port:             getEnv("PORT", "8000"),
		ClientID:         getEnv("OAUTH_CLIENT_ID", "client-app-demo"),
		ClientSecret:     getEnv("OAUTH_CLIENT_SECRET", "supersecret123"),
		RedirectURI:      getEnv("OAUTH_REDIRECT_URI", "http://localhost:8000/callback"),
		AuthServerAPI:    getEnv("AUTH_SERVER_API", "http://localhost:9000"),
		AuthServerWebURL: getEnv("AUTH_SERVER_WEB_URL", "http://localhost:5173"),
		FrontendOrigin:   getEnv("FRONTEND_ORIGIN", "http://localhost:5174"),
		FrontendURL:      getEnv("FRONTEND_URL", "http://localhost:5174"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
