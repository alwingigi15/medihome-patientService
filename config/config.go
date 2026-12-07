package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Config contains the database settings read from environment variables or .env.
type Config struct {
	DbHost         string
	DbUser         string
	DbPassword     string
	DbName         string
	DbPort         string
	SSLmode        string
	JwtSecret      string
	
	// Supabase Storage
	SupabaseURL        string
    SupabaseSecretKey string
    SupabaseBucket     string
}

// LoadConfig reads .env when present, then reads settings from the process
// environment. Existing environment variables take precedence over .env.
func LoadConfig() (Config, error) {
	if err := loadDotEnv(".env"); err != nil && !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("read .env: %w", err)
	}

	get := func(key string) (string, error) {
		value := strings.TrimSpace(os.Getenv(key))
		if value == "" {
			return "", fmt.Errorf("environment variable %s is required", key)
		}
		return value, nil
	}

	var cfg Config
	var err error
	if cfg.DbHost, err = get("DB_HOST"); err != nil {
		return Config{}, err
	}
	if cfg.DbUser, err = get("DB_USER"); err != nil {
		return Config{}, err
	}
	if cfg.DbPassword, err = get("DB_PASSWORD"); err != nil {
		return Config{}, err
	}
	if cfg.DbName, err = get("DB_NAME"); err != nil {
		return Config{}, err
	}
	if cfg.DbPort, err = get("DB_PORT"); err != nil {
		return Config{}, err
	}
	cfg.SSLmode = strings.TrimSpace(os.Getenv("SSL_MODE"))
	if cfg.SSLmode == "" {
		cfg.SSLmode = "disable"
	}
	cfg.JwtSecret = strings.TrimSpace(os.Getenv("JWT_SECRET"))
	// Supabase Storage configuration
    if cfg.SupabaseURL, err = get("SUPABASE_URL"); err != nil {
        return Config{}, err
    }

    if cfg.SupabaseSecretKey, err = get("SUPABASE_SECRET_KEY"); err != nil {
        return Config{}, err
    }

    if cfg.SupabaseBucket, err = get("SUPABASE_BUCKET"); err != nil {
        return Config{}, err
    }

	return cfg, nil
}

func loadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("invalid .env line: %q", line)
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		value = strings.Trim(value, "\"'")
		if key == "" {
			return fmt.Errorf("empty key in .env")
		}
		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, value); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}
