package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Port          string
	DBDriver      string
	DatabaseDSN   string
	StaticDir     string
	UploadDir     string
	Environment   string
	AllowUploads  bool
	MaxImageBytes int64
}

func Load() Config {
	_ = loadDotEnv(".env")

	return Config{
		Port:          getEnv("APP_PORT", "8080"),
		DBDriver:      getEnv("DB_DRIVER", "mysql"),
		DatabaseDSN:   getEnv("DATABASE_DSN", ""),
		StaticDir:     getEnv("STATIC_DIR", "web/static"),
		UploadDir:     getEnv("UPLOAD_DIR", "web/static/uploads"),
		Environment:   getEnv("APP_ENV", "development"),
		AllowUploads:  getEnv("ALLOW_UPLOADS", "true") == "true",
		MaxImageBytes: getEnvInt64("MAX_IMAGE_BYTES", 5*1024*1024),
	}
}

func loadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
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
		value := strings.TrimSpace(parts[1])
		value = strings.Trim(value, `"`)

		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		_ = os.Setenv(key, value)
	}
	return scanner.Err()
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt64(key string, fallback int64) int64 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	var parsed int64
	_, err := fmt.Sscanf(value, "%d", &parsed)
	if err != nil {
		return fallback
	}
	return parsed
}
