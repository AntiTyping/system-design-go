package config

import "os"

type Config struct {
	Port             string
	DatabaseURL      string
	RedisURL         string
	ElasticsearchURL string
	JWTSecret        string
	AllowedOrigins   string
}

func Load() *Config {
	return &Config{
		Port:             getEnv("PORT", "8080"),
		DatabaseURL:      getEnv("DATABASE_URL", "postgres://yelp:yelp_dev@localhost:5432/yelp?sslmode=disable"),
		RedisURL:         getEnv("REDIS_URL", "redis://localhost:6379"),
		ElasticsearchURL: getEnv("ELASTICSEARCH_URL", "http://localhost:9200"),
		JWTSecret:        getEnv("JWT_SECRET", "dev-secret-change-in-production"),
		AllowedOrigins:   getEnv("ALLOWED_ORIGINS", "http://localhost,http://localhost:5173"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
