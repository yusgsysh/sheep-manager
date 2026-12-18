package config

import (
	"reflect"
	"strings"
	"testing"
)

func TestValidateOffline(t *testing.T) {
	valid := Config{
		Mode:        ModeAll,
		Host:        "127.0.0.1",
		TokenSecret: "test-secret-test-secret-test-secret",
		OfflineMode: true,
	}
	if err := valid.ValidateOffline(); err != nil {
		t.Fatalf("valid offline config rejected: %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*Config)
		want   string
	}{
		{"mode", func(c *Config) { c.Mode = ModeAPI }, "SERVER_MODE"},
		{"public host", func(c *Config) { c.Host = "0.0.0.0" }, "127.0.0.1"},
		{"localhost host", func(c *Config) { c.Host = "localhost" }, "127.0.0.1"},
		{"secure cookies", func(c *Config) { c.SecureCookies = true }, "AUTH_SECURE_COOKIES"},
		{"cors", func(c *Config) { c.CORSOrigins = []string{"https://example.com"} }, "CORS_ORIGINS"},
		{"proxies", func(c *Config) { c.TrustedProxies = []string{"127.0.0.1"} }, "TRUSTED_PROXIES"},
		{"short secret", func(c *Config) { c.TokenSecret = "short" }, "AUTH_TOKEN_SECRET"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := valid
			tc.mutate(&cfg)
			err := cfg.ValidateOffline()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("ValidateOffline() error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestLoadTrustedProxies(t *testing.T) {
	t.Setenv("AUTH_TOKEN_SECRET", "test-secret-test-secret-test-secret")
	t.Setenv("TRUSTED_PROXIES", "127.0.0.1, 10.0.0.0/8")
	t.Setenv("DATABASE_DSN", "file::memory:")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"127.0.0.1", "10.0.0.0/8"}
	if !reflect.DeepEqual(cfg.TrustedProxies, want) {
		t.Fatalf("TrustedProxies = %v, want %v", cfg.TrustedProxies, want)
	}
}
