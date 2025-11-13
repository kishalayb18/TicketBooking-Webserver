package config

import (
	"os"
)

// Config holds configuration values
type Config struct {
	DBUser     string
	DBPass     string
	DBName     string
	DBHost     string
	DBPort     string
	SMTPHost   string
	SMTPPort   string
	SMTPUser   string
	SMTPPass   string
	ServerPort string
}

// Load reads env variables (with defaults) and returns Config
func Load() Config {
	config := Config{
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPass:     getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "ticketdb"),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		SMTPHost:   getEnv("SMTP_HOST", ""),
		SMTPPort:   getEnv("SMTP_PORT", "587"),
		SMTPUser:   getEnv("SMTP_USER", ""),
		SMTPPass:   getEnv("SMTP_PASS", ""),
		ServerPort: getEnv("SERVER_PORT", "8080"),
	}
	return config
}

func getEnv(key, def string) string {
	env := os.Getenv(key)
	if env == "" {
		return def
	}
	return env
}
