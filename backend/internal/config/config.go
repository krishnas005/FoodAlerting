package config

import (
	"bufio"
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env            string
	Host           string
	Port           string
	DatabaseURL    string
	JWTSecret      string
	AccessTTL      time.Duration
	RefreshTTL     time.Duration
	RedisURL       string
	CacheTTL       time.Duration
	KafkaBrokers   []string
	KafkaTopic     string
	KafkaGroup     string
	EmailProvider  string
	ResendAPIKey   string
	EmailFrom      string
	AppBaseURL     string
	FrontendOrigin string
}

func Load(envFile string) Config {
	file := readEnvFile(envFile)
	get := func(key, fallback string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		if v := file[key]; v != "" {
			return v
		}
		return fallback
	}
	number := func(key string, fallback int) time.Duration {
		if n, err := strconv.Atoi(get(key, "")); err == nil && n > 0 {
			return time.Duration(n)
		}
		return time.Duration(fallback)
	}
	return Config{
		Env:            get("APP_ENV", "development"),
		Host:           get("APP_HOST", "127.0.0.1"),
		Port:           get("APP_PORT", "8000"),
		DatabaseURL:    get("DATABASE_URL", ""),
		JWTSecret:      get("JWT_SECRET", ""),
		AccessTTL:      number("JWT_EXPIRATION_MINUTES", 15) * time.Minute,
		RefreshTTL:     number("REFRESH_TOKEN_DAYS", 7) * 24 * time.Hour,
		RedisURL:       get("REDIS_URL", ""),
		CacheTTL:       number("CACHE_TTL_SECONDS", 60) * time.Second,
		KafkaBrokers:   strings.Split(get("KAFKA_BOOTSTRAP_SERVERS", "localhost:9092"), ","),
		KafkaTopic:     get("KAFKA_RESTOCK_TOPIC", "food.item-restocked"),
		KafkaGroup:     get("KAFKA_CONSUMER_GROUP", "foodalert-go-worker"),
		EmailProvider:  get("EMAIL_PROVIDER", "mock"),
		ResendAPIKey:   get("RESEND_API_KEY", ""),
		EmailFrom:      get("EMAIL_FROM", ""),
		AppBaseURL:     strings.TrimRight(get("APP_BASE_URL", "http://localhost:5173"), "/"),
		FrontendOrigin: get("FRONTEND_ORIGIN", "http://localhost:5173"),
	}
}

func (c Config) ValidateAPI() error {
	if c.DatabaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	if len(c.JWTSecret) < 32 {
		return errors.New("JWT_SECRET must be at least 32 characters")
	}
	return nil
}

func (c Config) ValidateWorker() error {
	switch {
	case c.DatabaseURL == "":
		return errors.New("DATABASE_URL is required")
	case c.EmailProvider == "mock":
		return nil
	case c.EmailProvider != "resend":
		return errors.New("EMAIL_PROVIDER must be mock or resend")
	case c.ResendAPIKey == "" || c.EmailFrom == "":
		return errors.New("EMAIL_PROVIDER=resend requires RESEND_API_KEY and EMAIL_FROM")
	}
	return nil
}

func readEnvFile(path string) map[string]string {
	values := map[string]string{}
	f, err := os.Open(path)
	if err != nil {
		return values
	}
	defer f.Close()
	for s := bufio.NewScanner(f); s.Scan(); {
		line := strings.TrimSpace(strings.TrimPrefix(s.Text(), "\ufeff"))
		if key, value, ok := strings.Cut(line, "="); ok && !strings.HasPrefix(line, "#") {
			values[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	return values
}
