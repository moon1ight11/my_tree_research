package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func applyDefaults(c *Config) {
	if c.Server.Port == 0 {
		c.Server.Port = 8080
	}
	if c.Server.Mode == "" {
		c.Server.Mode = "development"
	}
	if c.JWT.TTLHours == 0 {
		c.JWT.TTLHours = 8
	}
	if c.JWT.CookieName == "" {
		c.JWT.CookieName = "access_token"
	}
	if c.Uploads.BaseDir == "" {
		c.Uploads.BaseDir = "./uploads"
	}
	if c.Uploads.MaxSizeMB == 0 {
		c.Uploads.MaxSizeMB = 5
	}
	if c.Uploads.MaxDimension == 0 {
		c.Uploads.MaxDimension = 1000
	}
	if c.Logger.Level == "" {
		c.Logger.Level = "INFO"
	}
	if c.Logger.Output == "" {
		c.Logger.Output = "stdout"
	}
	if c.Logger.FilePath == "" {
		c.Logger.FilePath = "./logs/app.log"
	}
	if c.Database.SSLMode == "" {
		c.Database.SSLMode = "disable"
	}
}

func applyEnv(c *Config) error {
	if v := os.Getenv("DB_PASSWORD"); v != "" {
		c.Database.Password = v
	}
	if v := os.Getenv("JWT_SECRET"); v != "" {
		c.JWT.Secret = v
	}

	if v := os.Getenv("SERVER_PORT"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("SERVER_PORT: %w", err)
		}
		c.Server.Port = n
	}
	if v := os.Getenv("SERVER_MODE"); v != "" {
		c.Server.Mode = v
	}
	if v := os.Getenv("DATABASE_HOST"); v != "" {
		c.Database.Host = v
	}
	if v := os.Getenv("DATABASE_PORT"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("DATABASE_PORT: %w", err)
		}
		c.Database.Port = n
	}
	if v := os.Getenv("DATABASE_NAME"); v != "" {
		c.Database.Name = v
	}
	if v := os.Getenv("DATABASE_USER"); v != "" {
		c.Database.User = v
	}
	if v := os.Getenv("DATABASE_SSLMODE"); v != "" {
		c.Database.SSLMode = v
	}
	if v := os.Getenv("JWT_TTL_HOURS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("JWT_TTL_HOURS: %w", err)
		}
		c.JWT.TTLHours = n
	}
	if v := os.Getenv("JWT_COOKIE_NAME"); v != "" {
		c.JWT.CookieName = v
	}
	if v := os.Getenv("UPLOADS_BASE_DIR"); v != "" {
		c.Uploads.BaseDir = v
	}
	if v := os.Getenv("LOGGER_LEVEL"); v != "" {
		c.Logger.Level = v
	}
	if v := os.Getenv("LOGGER_OUTPUT"); v != "" {
		c.Logger.Output = v
	}
	if v := os.Getenv("LOGGER_FILE_PATH"); v != "" {
		c.Logger.FilePath = v
	}
	if v := os.Getenv("CORS_ALLOWED_ORIGINS"); v != "" {
		parts := strings.Split(v, ",")
		origins := make([]string, 0, len(parts))
		for _, p := range parts {
			if s := strings.TrimSpace(p); s != "" {
				origins = append(origins, s)
			}
		}
		c.CORS.AllowedOrigins = origins
	}
	return nil
}

func validate(c *Config) error {
	if c.Database.Host == "" || c.Database.Name == "" || c.Database.User == "" {
		return fmt.Errorf("database host/name/user are required")
	}
	if c.Database.Password == "" {
		return fmt.Errorf("DB_PASSWORD is required")
	}
	if len(c.JWT.Secret) < 32 {
		return fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}
	if c.Server.Mode != "development" && c.Server.Mode != "production" {
		return fmt.Errorf("server.mode must be development or production")
	}
	return nil
}
