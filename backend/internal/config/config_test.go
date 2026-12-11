package config

import (
	"reflect"
	"testing"
)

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
