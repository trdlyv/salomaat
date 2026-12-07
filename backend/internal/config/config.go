package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// Config holds runtime configuration for the backend server.
type Config struct {
	AppPort           string
	AppEnv            string
	DBPath            string
	DBJournalMode     string
	UploadDir         string
	StaticDir         string
	JWTSecret         string
	JWTExpiresHours   int
	CORSAllowedOrigin string
	MaxImageSizeBytes int64
	MaxVideoSizeBytes int64
	AdminInitLogin    string
	AdminInitPassword string
}

// Load reads .env if present and constructs Config from environment variables.
func Load() Config {
	if envPath := strings.TrimSpace(os.Getenv("ENV_FILE")); envPath != "" {
		loadDotEnv(envPath)
	} else {
		loadDotEnv(".env")
		loadDotEnv("../cyberstay/.env")
	}

	return Config{
		AppPort:           getEnv("APP_PORT", "8080"),
		AppEnv:            getEnv("APP_ENV", "development"),
		DBPath:            getEnv("DB_PATH", "./data/app.db"),
		DBJournalMode:     getEnv("DB_JOURNAL_MODE", "WAL"),
		UploadDir:         getEnv("UPLOAD_DIR", "./uploads"),
		StaticDir:         getEnv("STATIC_DIR", "../frontend/dist"),
		JWTSecret:         getEnv("JWT_SECRET", "cyberstay_dev_secret_change_in_production_2026"),
		JWTExpiresHours:   getEnvInt("JWT_EXPIRES_HOURS", 72),
		CORSAllowedOrigin: getEnv("CORS_ALLOWED_ORIGIN", "*"),
		MaxImageSizeBytes: int64(getEnvInt("MAX_IMAGE_SIZE_MB", 10)) * 1024 * 1024,
		MaxVideoSizeBytes: int64(getEnvInt("MAX_VIDEO_SIZE_MB", 50)) * 1024 * 1024,
		AdminInitLogin:    getEnv("ADMIN_INIT_LOGIN", "admin"),
		AdminInitPassword: getEnv("ADMIN_INIT_PASSWORD", "admin12345"),
	}
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
		if os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
