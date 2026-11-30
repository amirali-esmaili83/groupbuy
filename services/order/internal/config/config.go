package config

import (
	"errors"
	"fmt"
	"os"
)

type Config struct {
	Port            string
	DatabaseURL     string
	JWTSecret       string
	CampaignBaseURL string
}

func Load() (Config, error) {
	user := getEnv("POSTGRES_USER", "groupbuy")
	password := getEnv("POSTGRES_PASSWORD", "groupbuy_pass")
	host := getEnv("POSTGRES_HOST", "localhost")
	port := getEnv("POSTGRES_PORT", "5432")
	dbName := getEnv("ORDER_DB_NAME", "order_db")
	campaignBaseURL := getEnv("CAMPAIGN_BASE_URL", "http://localhost:8082")

	databaseURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		user, password, host, port, dbName)

	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < 32 {
		return Config{}, errors.New("JWT_SECRET must be set and at least 32 characters")
	}

	return Config{
		Port:            getEnv("PORT", "8083"),
		DatabaseURL:     databaseURL,
		JWTSecret:       jwtSecret,
		CampaignBaseURL: campaignBaseURL,
	}, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value != "" {
		return value
	}
	return fallback
}
