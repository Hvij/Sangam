package config

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

// Config holds application configuration loaded from environment.
//
// ClickHouse credentials are NOT read from environment. They are configured through
// the in-app Settings page and stored AES-256-GCM encrypted in Postgres.
type Config struct {
	DBURL               string
	EncryptionKey       []byte
	SessionSecret       string
	HTTPAddr            string
	LogLevel            string
	CORSOrigins         []string
	MigrationsPath      string
	BootstrapEmail      string
	BootstrapPassword   string
	ExposeLoginDefaults bool
	TelemetryEnabled    bool
}

// Load reads configuration from optional .env file and environment variables.
func Load() (Config, error) {
	v := viper.New()
	v.SetEnvPrefix("SANGAM")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	loadEnvFile(v)

	v.SetDefault("HTTP_ADDR", ":8080")
	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("MIGRATIONS_PATH", "migrations")
	v.SetDefault("CORS_ORIGINS", "http://localhost:3000,http://localhost:5173")
	v.SetDefault("EXPOSE_LOGIN_DEFAULTS", true)
	v.SetDefault("TELEMETRY_ENABLED", false)

	encKeyB64 := v.GetString("ENCRYPTION_KEY")
	if encKeyB64 == "" {
		return Config{}, fmt.Errorf("SANGAM_ENCRYPTION_KEY is required")
	}
	encKey, err := decodeBase64Key(encKeyB64)
	if err != nil {
		return Config{}, fmt.Errorf("SANGAM_ENCRYPTION_KEY: %w", err)
	}

	sessionSecret := v.GetString("SESSION_SECRET")
	if sessionSecret == "" {
		return Config{}, fmt.Errorf("SANGAM_SESSION_SECRET is required")
	}

	dbURL := v.GetString("DB_URL")
	if dbURL == "" {
		return Config{}, fmt.Errorf("SANGAM_DB_URL is required")
	}

	origins := strings.Split(v.GetString("CORS_ORIGINS"), ",")
	for i := range origins {
		origins[i] = strings.TrimSpace(origins[i])
	}

	return Config{
		DBURL:               dbURL,
		EncryptionKey:       encKey,
		SessionSecret:       sessionSecret,
		HTTPAddr:            v.GetString("HTTP_ADDR"),
		LogLevel:            v.GetString("LOG_LEVEL"),
		CORSOrigins:         origins,
		MigrationsPath:      v.GetString("MIGRATIONS_PATH"),
		BootstrapEmail:      v.GetString("BOOTSTRAP_ADMIN_EMAIL"),
		BootstrapPassword:   v.GetString("BOOTSTRAP_ADMIN_PASSWORD"),
		ExposeLoginDefaults: v.GetBool("EXPOSE_LOGIN_DEFAULTS"),
		TelemetryEnabled:    v.GetBool("TELEMETRY_ENABLED"),
	}, nil
}

// loadEnvFile reads a dotenv file from the working directory when present.
// Keys must use the SANGAM_ prefix (e.g. SANGAM_DB_URL=...).
func loadEnvFile(v *viper.Viper) {
	candidates := []string{".env"}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, wd+"/.env")
	}
	seen := make(map[string]bool)
	for _, path := range candidates {
		if path == "" || seen[path] {
			continue
		}
		seen[path] = true
		if _, err := os.Stat(path); err != nil {
			continue
		}
		f := viper.New()
		f.SetConfigFile(path)
		f.SetConfigType("env")
		if err := f.ReadInConfig(); err != nil {
			continue
		}
		for _, key := range f.AllKeys() {
			k := strings.ToUpper(key)
			if strings.HasPrefix(k, "SANGAM_") {
				k = strings.TrimPrefix(k, "SANGAM_")
			}
			v.Set(k, f.Get(key))
		}
		return
	}
}

func decodeBase64Key(b64 string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, err
	}
	if len(key) != 32 {
		return nil, fmt.Errorf("encryption key must be 32 bytes, got %d", len(key))
	}
	return key, nil
}
