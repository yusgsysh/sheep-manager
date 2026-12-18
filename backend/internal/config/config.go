package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Mode selects whether the process also serves the built frontend.
type Mode string

const (
	ModeAll Mode = "all"
	ModeAPI Mode = "api"
)

// Config is the runtime configuration, loaded from environment variables.
type Config struct {
	Env     string
	Mode    Mode
	Host    string
	Port    string
	DataDir string

	DatabaseDriver string
	DatabaseDSN    string

	StorageDriver string
	StoragePath   string

	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	TokenSecret     string
	SecureCookies   bool

	AdminUsername string
	AdminPassword string

	Timezone       *time.Location
	TimezoneName   string
	CORSOrigins    []string
	TrustedProxies []string
	MaxUploadBytes int64

	FrontendDir string

	// OfflineMode is only set programmatically by the Android mobile wrapper.
	// It serves the embedded frontend without login and therefore is validated
	// to bind loopback only.
	OfflineMode bool
}

// Load reads configuration from the environment and validates the values the
// service cannot safely guess (token secret, timezone). The bootstrap
// administrator password is optional; when empty, the first-run setup page
// creates the account.
func Load() (Config, error) {
	cfg := Config{
		Env:            env("APP_ENV", "development"),
		Mode:           Mode(strings.ToLower(env("SERVER_MODE", string(ModeAll)))),
		Host:           env("SERVER_HOST", "0.0.0.0"),
		Port:           env("SERVER_PORT", "8080"),
		DataDir:        env("DATA_DIR", "./data"),
		DatabaseDriver: env("DATABASE_DRIVER", "sqlite"),
		DatabaseDSN:    os.Getenv("DATABASE_DSN"),
		StorageDriver:  env("STORAGE_DRIVER", "local"),
		StoragePath:    env("STORAGE_LOCAL_PATH", ""),
		TokenSecret:    os.Getenv("AUTH_TOKEN_SECRET"),
		AdminUsername:  env("ADMIN_USERNAME", "admin"),
		AdminPassword:  os.Getenv("ADMIN_PASSWORD"),
		TimezoneName:   env("APP_TIMEZONE", "Asia/Shanghai"),
		FrontendDir:    os.Getenv("FRONTEND_DIR"),
		MaxUploadBytes: 8 << 20,
	}
	var err error
	if cfg.AccessTokenTTL, err = durationEnv("AUTH_ACCESS_TOKEN_TTL", 15*time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.RefreshTokenTTL, err = durationEnv("AUTH_REFRESH_TOKEN_TTL", 30*24*time.Hour); err != nil {
		return Config{}, err
	}
	if cfg.SecureCookies, err = boolEnv("AUTH_SECURE_COOKIES", false); err != nil {
		return Config{}, err
	}
	if v := os.Getenv("MAX_UPLOAD_BYTES"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n <= 0 {
			return Config{}, fmt.Errorf("MAX_UPLOAD_BYTES must be a positive integer")
		}
		cfg.MaxUploadBytes = n
	}

	if cfg.Mode != ModeAll && cfg.Mode != ModeAPI {
		return Config{}, fmt.Errorf("SERVER_MODE must be %q or %q", ModeAll, ModeAPI)
	}
	if cfg.DatabaseDriver != "sqlite" {
		return Config{}, fmt.Errorf("DATABASE_DRIVER %q is not supported in V1; only sqlite is implemented", cfg.DatabaseDriver)
	}
	if cfg.StorageDriver != "local" {
		return Config{}, fmt.Errorf("STORAGE_DRIVER %q is not supported in V1; only local is implemented", cfg.StorageDriver)
	}
	if cfg.DatabaseDSN == "" {
		cfg.DatabaseDSN = "file:" + cfg.DataDir + "/sheep-manager.db" +
			"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_txlock=immediate"
	}
	if cfg.StoragePath == "" {
		cfg.StoragePath = cfg.DataDir + "/uploads"
	}
	if cfg.TokenSecret == "" {
		return Config{}, errors.New("AUTH_TOKEN_SECRET is required (generate one with: openssl rand -base64 48)")
	}
	if len(cfg.TokenSecret) < 32 {
		return Config{}, errors.New("AUTH_TOKEN_SECRET must be at least 32 characters")
	}

	loc, err := time.LoadLocation(cfg.TimezoneName)
	if err != nil {
		return Config{}, fmt.Errorf("APP_TIMEZONE %q: %w", cfg.TimezoneName, err)
	}
	cfg.Timezone = loc

	if v := os.Getenv("CORS_ORIGINS"); v != "" {
		for origin := range strings.SplitSeq(v, ",") {
			if origin = strings.TrimSpace(origin); origin != "" {
				cfg.CORSOrigins = append(cfg.CORSOrigins, origin)
			}
		}
	}
	if v := os.Getenv("TRUSTED_PROXIES"); v != "" {
		for proxy := range strings.SplitSeq(v, ",") {
			if proxy = strings.TrimSpace(proxy); proxy != "" {
				cfg.TrustedProxies = append(cfg.TrustedProxies, proxy)
			}
		}
	}
	return cfg, nil
}

// ValidateOffline enforces the safety invariants of mobile offline mode.
// Offline mode bypasses login, so it must serve only the embedded frontend and
// API on loopback with no cross-origin or reverse-proxy trust.
func (c Config) ValidateOffline() error {
	if !c.OfflineMode {
		return nil
	}
	if c.Mode != ModeAll {
		return fmt.Errorf("offline mode requires SERVER_MODE=%q", ModeAll)
	}
	if c.Host != "127.0.0.1" {
		return fmt.Errorf("offline mode requires SERVER_HOST=127.0.0.1, got %q", c.Host)
	}
	if c.SecureCookies {
		return errors.New("offline mode requires AUTH_SECURE_COOKIES=false")
	}
	if len(c.CORSOrigins) > 0 {
		return errors.New("offline mode does not allow CORS_ORIGINS")
	}
	if len(c.TrustedProxies) > 0 {
		return errors.New("offline mode does not allow TRUSTED_PROXIES")
	}
	if len(c.TokenSecret) < 32 {
		return errors.New("offline mode requires AUTH_TOKEN_SECRET with at least 32 characters")
	}
	return nil
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func durationEnv(key string, fallback time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("%s must be positive", key)
	}
	return d, nil
}

func boolEnv(key string, fallback bool) (bool, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s: %w", key, err)
	}
	return b, nil
}
