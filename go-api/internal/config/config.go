package config

import "os"

type Config struct {
	Port            string
	JWTSecret       string
	TokenTTLMinutes int
	ClientID        string
	ClientSecret    string
	NodeAPIBaseURL  string
}

func Load() Config {
	return Config{
		Port:            getEnv("PORT", "8080"),
		JWTSecret:       getEnv("JWT_SECRET", "dev-secret-change-me"),
		TokenTTLMinutes: 60,
		ClientID:        getEnv("API_CLIENT_ID", "demo-client"),
		ClientSecret:    getEnv("API_CLIENT_SECRET", "demo-secret"),
		NodeAPIBaseURL:  getEnv("NODE_API_BASE_URL", "http://localhost:3000"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}
