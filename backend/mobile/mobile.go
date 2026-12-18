// Package mobile exposes the offline Android wrapper API used by gomobile bind.
package mobile

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
	_ "time/tzdata"

	"github.com/yusgsysh/sheep-manager/backend/internal/app"
	"github.com/yusgsysh/sheep-manager/backend/internal/config"
)

var (
	mu      sync.Mutex
	current *instance
)

type instance struct {
	app    *app.App
	server *app.Server
	cancel context.CancelFunc
	done   chan error
	url    string
}

// Start launches the embedded Sheep Manager server on a random loopback port
// in offline mode and returns its base URL. The token secret must be at least
// 32 characters and should be generated and persisted by the Android shell.
func Start(dataDir, timezone, tokenSecret string) (string, error) {
	return start(dataDir, timezone, tokenSecret, "")
}

func start(dataDir, timezone, tokenSecret, frontendDir string) (string, error) {
	mu.Lock()
	defer mu.Unlock()
	if current != nil {
		return current.url, nil
	}
	if dataDir == "" {
		return "", errors.New("data directory is required")
	}
	if len(tokenSecret) < 32 {
		return "", errors.New("token secret must be at least 32 characters")
	}
	if timezone == "" {
		timezone = "Asia/Shanghai"
	}
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return "", fmt.Errorf("timezone %q: %w", timezone, err)
	}
	dataDir, err = filepath.Abs(dataDir)
	if err != nil {
		return "", fmt.Errorf("resolve data directory: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(dataDir, "uploads"), 0o700); err != nil {
		return "", fmt.Errorf("create data directory: %w", err)
	}

	cfg := config.Config{
		Env:            "production",
		Mode:           config.ModeAll,
		Host:           "127.0.0.1",
		Port:           "0",
		DataDir:        dataDir,
		DatabaseDriver: "sqlite",
		DatabaseDSN: "file:" + filepath.Join(dataDir, "sheep-manager.db") +
			"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_txlock=immediate",
		StorageDriver:   "local",
		StoragePath:     filepath.Join(dataDir, "uploads"),
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 30 * 24 * time.Hour,
		TokenSecret:     tokenSecret,
		SecureCookies:   false,
		AdminUsername:   "local",
		Timezone:        loc,
		TimezoneName:    timezone,
		MaxUploadBytes:  8 << 20,
		FrontendDir:     frontendDir,
		OfflineMode:     true,
	}
	if err := cfg.ValidateOffline(); err != nil {
		return "", err
	}

	application, err := app.New(context.Background(), cfg)
	if err != nil {
		return "", err
	}
	server, err := application.Start()
	if err != nil {
		_ = application.Close()
		return "", err
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- server.Wait(ctx)
	}()
	current = &instance{
		app:    application,
		server: server,
		cancel: cancel,
		done:   done,
		url:    server.URL(),
	}
	return current.url, nil
}

// Stop shuts down the embedded server and closes its database. Calling Stop
// when no server is running is a no-op.
func Stop() error {
	mu.Lock()
	inst := current
	current = nil
	mu.Unlock()
	if inst == nil {
		return nil
	}
	inst.cancel()
	var waitErr error
	select {
	case waitErr = <-inst.done:
	case <-time.After(15 * time.Second):
		waitErr = errors.New("timed out waiting for server shutdown")
	}
	closeErr := inst.app.Close()
	return errors.Join(waitErr, closeErr)
}
