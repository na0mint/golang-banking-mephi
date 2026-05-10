package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	JWTSecret string

	PGPPassphrase string
	HMACSecret    string

	SMTPHost string
	SMTPPort int
	SMTPUser string
	SMTPPass string

	Port                   string
	LogLevel               string
	SchedulerIntervalHours int
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	smtpPort, _ := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	schedulerHours, _ := strconv.Atoi(getEnv("SCHEDULER_INTERVAL_HOURS", "12"))

	cfg := &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "banking_db"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		JWTSecret: getEnv("JWT_SECRET", "change-me"),

		PGPPassphrase: getEnv("PGP_PASSPHRASE", "pgp-passphrase"),
		HMACSecret:    getEnv("HMAC_SECRET", "hmac-secret"),

		SMTPHost: getEnv("SMTP_HOST", "smtp.example.com"),
		SMTPPort: smtpPort,
		SMTPUser: getEnv("SMTP_USER", "noreply@example.com"),
		SMTPPass: getEnv("SMTP_PASS", ""),

		Port:                   getEnv("PORT", "8080"),
		LogLevel:               getEnv("LOG_LEVEL", "info"),
		SchedulerIntervalHours: schedulerHours,
	}

	if cfg.JWTSecret == "change-me" {
		return nil, fmt.Errorf("необходимо задать JWT_SECRET")
	}

	return cfg, nil
}

func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode,
	)
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
