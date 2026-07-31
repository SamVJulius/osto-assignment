package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseHost       string
	DatabasePort       string
	DatabaseUser       string
	DatabasePassword   string
	DatabaseName       string
	SessionTimeout     time.Duration
	MaxLoginAttempts   int
	LockoutDuration    time.Duration
}

func LoadConfig() (*Config, error) {
	// Try loading from .env.local first, fallback to .env if local doesn't exist
	if err := godotenv.Load(".env.local"); err != nil {
		godotenv.Load(".env")
	}

	sessionTimeoutStr := getEnv("SESSION_TIMEOUT", "30m")
	sessionTimeout, err := time.ParseDuration(sessionTimeoutStr)
	if err != nil {
		sessionTimeout = 30 * time.Minute
	}

	maxLoginAttemptsStr := getEnv("MAX_LOGIN_ATTEMPTS", "5")
	maxLoginAttempts, err := strconv.Atoi(maxLoginAttemptsStr)
	if err != nil {
		maxLoginAttempts = 5
	}

	lockoutDurationStr := getEnv("LOCKOUT_DURATION", "15m")
	lockoutDuration, err := time.ParseDuration(lockoutDurationStr)
	if err != nil {
		lockoutDuration = 15 * time.Minute
	}

	return &Config{
		DatabaseHost:       getEnv("DATABASE_HOST", "localhost"),
		DatabasePort:       getEnv("DATABASE_PORT", "5432"),
		DatabaseUser:       getEnv("DATABASE_USER", "postgres"),
		DatabasePassword:   getEnv("DATABASE_PASSWORD", "postgres"),
		DatabaseName:       getEnv("DATABASE_NAME", "osto_auth"),
		SessionTimeout:     sessionTimeout,
		MaxLoginAttempts:   maxLoginAttempts,
		LockoutDuration:    lockoutDuration,
	}, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	log.Printf("Environment variable %s not set, using default: %s", key, fallback)
	return fallback
}
