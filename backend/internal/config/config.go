package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
	StoragePath string
}

func Load() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "host=localhost user=postgres password=postgres dbname=couple_journal port=5432 sslmode=disable TimeZone=Asia/Shanghai"),
		JWTSecret:   getEnv("JWT_SECRET", "default-secret-change-in-production"),
		StoragePath: getEnv("STORAGE_PATH", "./uploads"),
	}
}

func (c *Config) DSN() string {
	// Support both DATABASE_URL format and individual params
	if c.DatabaseURL != "" && !isPostgresURL(c.DatabaseURL) {
		return c.DatabaseURL
	}
	return c.DatabaseURL
}

func isPostgresURL(s string) bool {
	return len(s) > 0 && (s[0] == '/' || s[0] == '.')
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func (c *Config) TokenExpiry() time.Duration {
	return 7 * 24 * time.Hour
}

func (c *Config) MaxUploadSize() int64 {
	return 10 << 20 // 10MB
}

func (c *Config) AllowedEmotions() []string {
	return []string{"happy", "sad", "angry", "miss", "calm", "excited"}
}

func (c *Config) AllowedVisibilities() []string {
	return []string{"private", "partner", "shared"}
}

func (c *Config) AllowedImageTypes() map[string]bool {
	return map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
		".webp": true,
	}
}

func (c *Config) String() string {
	return fmt.Sprintf("Config{Port: %s, StoragePath: %s}", c.Port, c.StoragePath)
}
