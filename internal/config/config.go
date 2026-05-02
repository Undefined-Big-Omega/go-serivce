package config

import (
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL  string
	JWTSecret    string
	PGPPublicKey string
	HMACSecret   string
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPass     string
	ServerPort   string
	LogLevel     string
}

func Load() *Config {
	smtpPort, _ := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	return &Config{
		DatabaseURL:  getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/bankdb?sslmode=disable"),
		JWTSecret:    getEnv("JWT_SECRET", "changeme_jwt_secret"),
		PGPPublicKey: getEnv("PGP_PUBLIC_KEY", ""),
		HMACSecret:   getEnv("HMAC_SECRET", "changeme_hmac_secret"),
		SMTPHost:     getEnv("SMTP_HOST", "smtp.example.com"),
		SMTPPort:     smtpPort,
		SMTPUser:     getEnv("SMTP_USER", "noreply@example.com"),
		SMTPPass:     getEnv("SMTP_PASS", ""),
		ServerPort:   getEnv("SERVER_PORT", "8080"),
		LogLevel:     getEnv("LOG_LEVEL", "info"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
