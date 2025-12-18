package config

import (
	"log"
	"os"
	"strings"
)

type PosSSOConfig struct {
	BaseURL      string
	ClientID     string
	ClientSecret string
	XPosKey      string
}

func LoadPosSSOConfig() *PosSSOConfig {
	cfg := &PosSSOConfig{
		BaseURL:      strings.TrimRight(os.Getenv("SSO_URL"), "/"),
		ClientID:     os.Getenv("SSO_CLIENT_ID"),
		ClientSecret: os.Getenv("SSO_CLIENT_SECRET"),
		XPosKey:      os.Getenv("SSO_X_POS_KEY"),
	}

	// Fail fast biar nggak debugging tanpa ujung
	if cfg.BaseURL == "" || cfg.ClientID == "" || cfg.ClientSecret == "" || cfg.XPosKey == "" {
		log.Fatal("POS SSO config missing: SSO_URL/SSO_CLIENT_ID/SSO_CLIENT_SECRET/SSO_X_POS_KEY")
	}
	return cfg
}
