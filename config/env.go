package config

import "os"

var (
	PORT            string = getEnv("PORT", ":3000")
	DB_CONN_STR     string = getEnv("DB_CONN_STR", "")
	SMTP_PASSWORD   string = getEnv("SMTP_PASSWORD", "xxxxxxxxx")
	SMTP_HOST       string = getEnv("SMTP_HOST", "smtp.gmail.com")
	SMTP_PORT       string = getEnv("SMTP_PORT", "400")
	SMTP_USER       string = getEnv("SMTP_USER", "me@gmail.com")
	PUBLIC_QR_PATH  string = getEnv("PUBLIC_QR_PATH", "./temp/public/")
	PROTECT_API_KEY string = getEnv("PROTECT_API_KEY", "xxxxx")
)

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
