package auth_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/yusgsysh/sheep-manager/backend/internal/auth"
	"github.com/yusgsysh/sheep-manager/backend/internal/config"
	"github.com/yusgsysh/sheep-manager/backend/internal/testutil"
)

func TestConcurrentRefreshAllowsExactlyOneRotation(t *testing.T) {
	client, _ := testutil.Client(t)
	ctx := context.Background()
	user, err := client.AdminUser.Create().SetUsername("admin").SetPasswordHash("unused").Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	service := auth.NewService(client, config.Config{
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 24 * time.Hour,
		TokenSecret:     "test-secret-test-secret-test-secret",
	})

	for range 100 {
		sessionID := uuid.New()
		raw, hash, err := auth.NewRefreshToken(sessionID.String())
		if err != nil {
			t.Fatal(err)
		}
		_, err = client.AuthSession.Create().
			SetID(sessionID).
			SetOwnerID(user.ID).
			SetRefreshTokenHash(hash).
			SetExpiresAt(time.Now().Add(time.Hour)).
			Save(ctx)
		if err != nil {
			t.Fatal(err)
		}

		start := make(chan struct{})
		results := make([]auth.Tokens, 2)
		errs := make([]error, 2)
		var wg sync.WaitGroup
		for i := range 2 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				results[i], errs[i] = service.Refresh(ctx, raw)
			}()
		}
		close(start)
		wg.Wait()

		successes := 0
		var winner auth.Tokens
		for i := range 2 {
			if errs[i] == nil {
				successes++
				winner = results[i]
			}
		}
		if successes != 1 {
			t.Fatalf("concurrent refresh successes = %d, errs = %v", successes, errs)
		}
		if _, err := service.Refresh(ctx, winner.RefreshToken); err != nil {
			t.Fatalf("winning token was invalidated by the losing request: %v", err)
		}
	}
}
