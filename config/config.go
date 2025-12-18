package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	Port string
	Name string
	Env  string
}

type GoogleOAuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

// LoadConfig loads configuration from .env file and environment variables
func LoadConfig() *AppConfig {
	// Load .env file
	_ = godotenv.Load()

	cfg := &AppConfig{
		Port: getEnv("APP_PORT", "3000"),
		Name: getEnv("APP_NAME", "freelance_market"),
		Env:  getEnv("ENV", "development"),
	}

	log.Printf("Config loaded | Port: %s, Name: %s, Env: %s",
		cfg.Port, cfg.Name, cfg.Env)

	return cfg
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}

func LoadGoogleOAuthConfig() *GoogleOAuthConfig {
	return &GoogleOAuthConfig{
		ClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
		ClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
		RedirectURL:  getEnv("GOOGLE_REDIRECT_URL", ""),
	}
}
