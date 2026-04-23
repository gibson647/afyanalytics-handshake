package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	DBPath         string
	AfyaBaseURL    string
	PlatformName   string
	PlatformKey    string
	PlatformSecret string
	CallbackURL    string
}

func Load() Config {
	_ = godotenv.Load()

	cfg := Config{
		Port:           getEnv("PORT", "8080", false),
		DBPath:         getEnv("DATABASE_URL", "./data/afya.db", false),
		AfyaBaseURL:    getEnv("AFYA_BASE_URL", "", true),
		PlatformName:   getEnv("PLATFORM_NAME", "", true),
		PlatformKey:    getEnv("PLATFORM_KEY", "", true),
		PlatformSecret: getEnv("PLATFORM_SECRET", "", true),
		CallbackURL:    getEnv("CALLBACK_URL", "", true),
	}

	return cfg
}

func getEnv(key, fallback string, required bool) string {
	v := os.Getenv(key)
	if v == "" {
		if required {
			log.Fatalf("missing required env var: %s", key)
		}
		return fallback
	}
	return v
}
