package config

import "os"

type Config struct {
	Port                string
	DBPath              string
	SessionCookieSecure bool
}

func Load() Config {
	return Config{
		Port:                getEnv("PORT", "8080"),
		DBPath:              getEnv("DB_PATH", "followup.db"),
		SessionCookieSecure: getEnv("SESSION_COOKIE_SECURE", "true") == "true",
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
