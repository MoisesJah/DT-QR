package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"qr-api/internal/auth"
	"qr-api/internal/client"
	"qr-api/internal/config"
	"qr-api/internal/handler"
)

func newTestApp(t *testing.T, nodeAPIURL string) (*fiber.App, *auth.TokenIssuer, config.Config) {
	t.Helper()

	cfg := config.Config{
		JWTSecret:       "test-secret",
		TokenTTLMinutes: 60,
		ClientID:        "demo-client",
		ClientSecret:    "demo-secret",
		NodeAPIBaseURL:  nodeAPIURL,
	}

	issuer := auth.NewTokenIssuer(cfg.JWTSecret, cfg.TokenTTLMinutes)
	nodeClient := client.NewNodeClient(cfg.NodeAPIBaseURL)
	h := handler.New(cfg, issuer, nodeClient)

	app := fiber.New()
	app.Post("/api/v1/auth/token", h.IssueToken)
	app.Post("/api/v1/qr", auth.Protect(issuer), h.DecomposeQR)

	return app, issuer, cfg
}

func TestIssueTokenWithValidCredentials(t *testing.T) {
	app, _, cfg := newTestApp(t, "")

	body, _ := json.Marshal(map[string]string{
		"clientId":     cfg.ClientID,
		"clientSecret": cfg.ClientSecret,
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/token", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestIssueTokenWithInvalidCredentials(t *testing.T) {
	app, _, _ := newTestApp(t, "")

	body, _ := json.Marshal(map[string]string{
		"clientId":     "wrong",
		"clientSecret": "wrong",
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/token", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestDecomposeQRRejectsMissingToken(t *testing.T) {
	app, _, _ := newTestApp(t, "")

	body, _ := json.Marshal(map[string]interface{}{
		"matrix": [][]float64{{1, 2}, {3, 4}},
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/qr", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestDecomposeQRWithValidTokenAggregatesStatistics(t *testing.T) {
	nodeServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(client.StatisticsResponse{
			Max: 10, Min: -10, Average: 0, Sum: 0,
			Diagonal:    []client.MatrixDiagonalInfo{{Name: "q", IsDiagonal: false}},
			AnyDiagonal: false,
		})
	}))
	defer nodeServer.Close()

	app, issuer, cfg := newTestApp(t, nodeServer.URL)
	token, err := issuer.Issue(cfg.ClientID)
	if err != nil {
		t.Fatalf("failed to issue token: %v", err)
	}

	body, _ := json.Marshal(map[string]interface{}{
		"matrix": [][]float64{{1, 2}, {3, 4}},
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/qr", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var result struct {
		Q          [][]float64 `json:"q"`
		R          [][]float64 `json:"r"`
		Statistics struct {
			Max float64 `json:"max"`
		} `json:"statistics"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if result.Statistics.Max != 10 {
		t.Fatalf("expected statistics to be forwarded, got max=%f", result.Statistics.Max)
	}
	if len(result.Q) != 2 || len(result.R) != 2 {
		t.Fatalf("expected Q and R to be 2x2, got Q=%v R=%v", result.Q, result.R)
	}
}

func TestDecomposeQRRejectsInvalidMatrix(t *testing.T) {
	app, issuer, cfg := newTestApp(t, "")
	token, _ := issuer.Issue(cfg.ClientID)

	body, _ := json.Marshal(map[string]interface{}{
		"matrix": [][]float64{},
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/qr", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}
