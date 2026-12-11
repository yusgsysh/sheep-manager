package config

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

var (
	envCall     = regexp.MustCompile(`\benv\("([A-Z0-9_]+)"`)
	getenvCall  = regexp.MustCompile(`\bos\.Getenv\("([A-Z0-9_]+)"\)`)
	helperCall  = regexp.MustCompile(`\b(?:durationEnv|boolEnv)\("([A-Z0-9_]+)"`)
	envLine     = regexp.MustCompile(`^([A-Z0-9_]+)=(.*)$`)
	configBytes = func(t *testing.T) []byte {
		t.Helper()
		body, err := os.ReadFile("config.go")
		if err != nil {
			t.Fatal(err)
		}
		return body
	}
)

func configSourceKeys(t *testing.T) map[string]bool {
	t.Helper()
	body := string(configBytes(t))
	keys := map[string]bool{}
	for _, match := range envCall.FindAllStringSubmatch(body, -1) {
		keys[match[1]] = true
	}
	for _, match := range getenvCall.FindAllStringSubmatch(body, -1) {
		keys[match[1]] = true
	}
	for _, match := range helperCall.FindAllStringSubmatch(body, -1) {
		keys[match[1]] = true
	}
	return keys
}

func parseEnvExample(t *testing.T) map[string]string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", ".env.example"))
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]string{}
	for _, line := range strings.Split(string(body), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		match := envLine.FindStringSubmatch(line)
		if match == nil {
			t.Fatalf(".env.example: cannot parse %q", line)
		}
		key, value := match[1], match[2]
		if _, exists := values[key]; exists {
			t.Fatalf(".env.example: duplicate key %s", key)
		}
		values[key] = value
	}
	return values
}

func TestEnvExampleAndConfigReadTheSameKeys(t *testing.T) {
	source := configSourceKeys(t)
	example := parseEnvExample(t)
	for key := range source {
		if _, ok := example[key]; !ok {
			t.Errorf(".env.example is missing %s", key)
		}
	}
	for key := range example {
		if !source[key] {
			t.Errorf(".env.example documents %s, but config.Load never reads it", key)
		}
	}
}

func TestEnvExampleValuesAreValid(t *testing.T) {
	example := parseEnvExample(t)
	if len(example["AUTH_TOKEN_SECRET"]) < 32 {
		t.Errorf("AUTH_TOKEN_SECRET placeholder must be at least 32 characters")
	}
	if example["AUTH_TOKEN_SECRET"] == "change-me-generate-with-openssl-rand-base64-48" {
		t.Errorf(".env.example still contains the old committed secret")
	}
	if example["SERVER_MODE"] != "all" && example["SERVER_MODE"] != "api" {
		t.Errorf("SERVER_MODE=%q", example["SERVER_MODE"])
	}
	if example["DATABASE_DRIVER"] != "sqlite" {
		t.Errorf("DATABASE_DRIVER=%q; V1 only supports sqlite", example["DATABASE_DRIVER"])
	}
	if example["STORAGE_DRIVER"] != "local" {
		t.Errorf("STORAGE_DRIVER=%q; V1 only supports local storage", example["STORAGE_DRIVER"])
	}
	if _, err := time.LoadLocation(example["APP_TIMEZONE"]); err != nil {
		t.Errorf("APP_TIMEZONE=%q: %v", example["APP_TIMEZONE"], err)
	}
	for _, key := range []string{"AUTH_ACCESS_TOKEN_TTL", "AUTH_REFRESH_TOKEN_TTL"} {
		value, err := time.ParseDuration(example[key])
		if err != nil || value <= 0 {
			t.Errorf("%s=%q is not a positive duration", key, example[key])
		}
	}
	if _, err := strconv.ParseBool(example["AUTH_SECURE_COOKIES"]); err != nil {
		t.Errorf("AUTH_SECURE_COOKIES=%q: %v", example["AUTH_SECURE_COOKIES"], err)
	}
	if n, err := strconv.ParseInt(example["MAX_UPLOAD_BYTES"], 10, 64); err != nil || n <= 0 {
		t.Errorf("MAX_UPLOAD_BYTES=%q is not a positive integer", example["MAX_UPLOAD_BYTES"])
	}
	for _, pragma := range []string{"journal_mode(WAL)", "busy_timeout(5000)", "foreign_keys(1)"} {
		if !strings.Contains(example["DATABASE_DSN"], pragma) {
			t.Errorf("DATABASE_DSN is missing %s", pragma)
		}
	}
}

func clearConfigEnv(t *testing.T) {
	t.Helper()
	for key := range configSourceKeys(t) {
		t.Setenv(key, "")
	}
	t.Setenv("AUTH_TOKEN_SECRET", "test-secret-test-secret-test-secret")
}

func TestLoadDefaults(t *testing.T) {
	clearConfigEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Env != "development" || cfg.Mode != ModeAll || cfg.Host != "0.0.0.0" || cfg.Port != "8080" {
		t.Errorf("server defaults = %+v", cfg)
	}
	if cfg.DataDir != "./data" || cfg.DatabaseDriver != "sqlite" || cfg.StorageDriver != "local" {
		t.Errorf("storage defaults = %+v", cfg)
	}
	if cfg.AccessTokenTTL != 15*time.Minute || cfg.RefreshTokenTTL != 720*time.Hour {
		t.Errorf("token TTL defaults = %v / %v", cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	}
	if cfg.AdminUsername != "admin" || cfg.TimezoneName != "Asia/Shanghai" || cfg.MaxUploadBytes != 8<<20 {
		t.Errorf("admin/timezone/upload defaults = %+v", cfg)
	}
	if cfg.SecureCookies {
		t.Error("AUTH_SECURE_COOKIES must default to false")
	}
	if cfg.DatabaseDSN == "" || cfg.StoragePath == "" {
		t.Errorf("derived paths are empty: %+v", cfg)
	}
}

func TestLoadRejectsUnsupportedDeployments(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"postgres", map[string]string{"DATABASE_DRIVER": "postgres"}, "only sqlite"},
		{"s3", map[string]string{"STORAGE_DRIVER": "s3"}, "only local"},
		{"mode", map[string]string{"SERVER_MODE": "worker"}, "SERVER_MODE"},
		{"short secret", map[string]string{"AUTH_TOKEN_SECRET": "short"}, "at least 32"},
		{"upload", map[string]string{"MAX_UPLOAD_BYTES": "0"}, "positive integer"},
		{"timezone", map[string]string{"APP_TIMEZONE": "Mars/Olympus"}, "APP_TIMEZONE"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearConfigEnv(t)
			for key, value := range tc.env {
				t.Setenv(key, value)
			}
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Load() error = %v, want substring %q", err, tc.want)
			}
		})
	}
}
