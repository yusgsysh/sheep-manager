package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yusgsysh/sheep-manager/backend/internal/app"
	"github.com/yusgsysh/sheep-manager/backend/internal/config"
)

func TestEconomicsHTTPFlow(t *testing.T) {
	dir := t.TempDir()
	application, err := app.New(context.Background(), config.Config{
		Env:             "test",
		Mode:            config.ModeAPI,
		Host:            "127.0.0.1",
		Port:            "0",
		DatabaseDSN:     "file:" + filepath.Join(dir, "economics.db") + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)",
		StoragePath:     filepath.Join(dir, "uploads"),
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 24 * time.Hour,
		TokenSecret:     "test-economics-secret-test-economics-1",
		AdminUsername:   "admin",
		AdminPassword:   "economics-password",
		Timezone:        time.UTC,
		TimezoneName:    "UTC",
		MaxUploadBytes:  8 << 20,
	})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	t.Cleanup(func() { _ = application.Close() })
	server := httptest.NewServer(application.Engine())
	t.Cleanup(server.Close)

	loginBody, _ := json.Marshal(map[string]string{"username": "admin", "password": "economics-password"})
	resp, err := http.Post(server.URL+"/api/v1/auth/login", "application/json", bytes.NewReader(loginBody))
	if err != nil {
		t.Fatal(err)
	}
	var tokens struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokens); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if tokens.AccessToken == "" {
		t.Fatal("login returned no access token")
	}

	do := func(method, path string, body string) (*http.Response, []byte) {
		t.Helper()
		req, err := http.NewRequest(method, server.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+tokens.AccessToken)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		payload, _ := io.ReadAll(resp.Body)
		return resp, payload
	}

	createBody := `{"type":"expense","cost_category_id":"feed","amount":"100.50","transaction_date":"2026-01-05","description":"精饲料"}`
	resp, payload := do(http.MethodPost, "/api/v1/economics/transactions", createBody)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create transaction = %d: %s", resp.StatusCode, payload)
	}
	var created struct {
		ID     string `json:"id"`
		Amount string `json:"amount"`
	}
	if err := json.Unmarshal(payload, &created); err != nil {
		t.Fatal(err)
	}
	if created.ID == "" || created.Amount != "100.50" {
		t.Fatalf("created = %+v", created)
	}

	resp, payload = do(http.MethodGet, "/api/v1/economics/dashboard", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("dashboard = %d: %s", resp.StatusCode, payload)
	}
	var dashboard struct {
		Summary struct {
			TotalRevenue string `json:"total_revenue"`
			TotalCost    string `json:"total_cost"`
			NetProfit    string `json:"net_profit"`
		} `json:"summary"`
	}
	if err := json.Unmarshal(payload, &dashboard); err != nil {
		t.Fatal(err)
	}
	if dashboard.Summary.TotalCost != "100.50" || dashboard.Summary.NetProfit != "-100.50" {
		t.Fatalf("dashboard summary = %+v", dashboard.Summary)
	}

	resp, payload = do(http.MethodGet, "/api/v1/economics/export/transactions", "")
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/csv") {
		t.Fatalf("export = %d %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	if !strings.Contains(string(payload), "feed") || !strings.Contains(string(payload), "100.50") {
		t.Fatalf("export body = %s", payload)
	}

	// Reversing with an empty body is valid and nets the cost back to zero.
	resp, payload = do(http.MethodPost, "/api/v1/economics/transactions/"+created.ID+"/reverse", "")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("reverse = %d: %s", resp.StatusCode, payload)
	}
	resp, payload = do(http.MethodGet, "/api/v1/economics/dashboard", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("dashboard after reverse = %d: %s", resp.StatusCode, payload)
	}
	if err := json.Unmarshal(payload, &dashboard); err != nil {
		t.Fatal(err)
	}
	if dashboard.Summary.TotalCost != "0.00" {
		t.Fatalf("total cost after reverse = %s", dashboard.Summary.TotalCost)
	}

	// Import accepts category codes from CSV.
	resp, payload = do(http.MethodPost, "/api/v1/economics/import/transactions", `{"csv":"type,transaction_date,category_code,amount\nrevenue,2026-01-06,live_sheep,900.00\n"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("import = %d: %s", resp.StatusCode, payload)
	}
	var imported struct {
		Imported int      `json:"imported"`
		Errors   []string `json:"errors"`
	}
	if err := json.Unmarshal(payload, &imported); err != nil {
		t.Fatal(err)
	}
	if imported.Imported != 1 || len(imported.Errors) != 0 {
		t.Fatalf("imported = %+v", imported)
	}

	// Selling a sheep with sale price and jin weight records live-sheep revenue.
	resp, payload = do(http.MethodPost, "/api/v1/sheep", `{"sex":"female","name":"出售测试"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create sheep = %d: %s", resp.StatusCode, payload)
	}
	var createdSheep struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(payload, &createdSheep); err != nil {
		t.Fatal(err)
	}
	resp, payload = do(http.MethodPost, "/api/v1/sheep/"+createdSheep.ID+"/status", `{"status":"sold","changed_date":"2026-01-07","sale_price":"1500.00","sale_weight_jin":"120.5"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("sell sheep = %d: %s", resp.StatusCode, payload)
	}
	resp, payload = do(http.MethodGet, "/api/v1/economics/dashboard", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("dashboard after sale = %d: %s", resp.StatusCode, payload)
	}
	if err := json.Unmarshal(payload, &dashboard); err != nil {
		t.Fatal(err)
	}
	if dashboard.Summary.TotalRevenue != "2400.00" {
		t.Fatalf("total revenue after sale = %s, want 2400.00", dashboard.Summary.TotalRevenue)
	}

	// Closing a period blocks subsequent writes with a clear 409 code.
	resp, payload = do(http.MethodPost, "/api/v1/economics/periods/close", `{"month":"2026-01"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("close period = %d: %s", resp.StatusCode, payload)
	}
	resp, payload = do(http.MethodPost, "/api/v1/economics/transactions", createBody)
	if resp.StatusCode != http.StatusConflict || !strings.Contains(string(payload), "period_closed") {
		t.Fatalf("create in closed period = %d: %s", resp.StatusCode, payload)
	}
}
