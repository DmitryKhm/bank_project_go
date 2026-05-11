package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort                string
	DBHost                 string
	DBPort                 string
	DBUser                 string
	DBPassword             string
	DBName                 string
	DBSSLMode              string
	JWTSecret              string
	CardHMACSecret         string
	CardPGPKey             string
	SMTPHost               string
	SMTPPort               int
	SMTPUser               string
	SMTPPass               string
	SMTPFrom               string
	LogLevel               string
	SchedulerIntervalHours int
}

func Load() (*Config, error) {
	_ = godotenv.Load()
	smtpPort, _ := strconv.Atoi(getenv("SMTP_PORT", "587"))
	interval, _ := strconv.Atoi(getenv("SCHEDULER_INTERVAL_HOURS", "12"))
	cfg := &Config{
		AppPort: getenv("APP_PORT", "8080"), DBHost: getenv("DB_HOST", "localhost"), DBPort: getenv("DB_PORT", "5432"),
		DBUser: getenv("DB_USER", "postgres"), DBPassword: getenv("DB_PASSWORD", "postgres"), DBName: getenv("DB_NAME", "bank_db"), DBSSLMode: getenv("DB_SSLMODE", "disable"),
		JWTSecret: getenv("JWT_SECRET", "change_me"), CardHMACSecret: getenv("CARD_HMAC_SECRET", "change_me_hmac"), CardPGPKey: getenv("CARD_PGP_KEY", "change_me_card"),
		SMTPHost: getenv("SMTP_HOST", "smtp.example.com"), SMTPPort: smtpPort, SMTPUser: getenv("SMTP_USER", ""), SMTPPass: getenv("SMTP_PASS", ""), SMTPFrom: getenv("SMTP_FROM", getenv("SMTP_USER", "noreply@example.com")),
		LogLevel: getenv("LOG_LEVEL", "info"), SchedulerIntervalHours: interval,
	}
	if cfg.JWTSecret == "change_me" {
		return cfg, nil
	}
	return cfg, nil
}

func (c *Config) DSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s", c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode)
}
func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
