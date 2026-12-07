package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"construct/backend/internal/platform/config"
)

func TestHealthRouteRegistered(t *testing.T) {
	app := New(nil, config.Config{AllowedOrigins: "http://localhost:5173"})

	hasRootHealth := false
	hasV1Health := false

	for _, r := range app.GetRoutes(true) {
		if r.Method == "GET" && r.Path == "/health" {
			hasRootHealth = true
		}
		if r.Method == "GET" && r.Path == "/api/v1/health" {
			hasV1Health = true
		}
	}

	if !hasRootHealth {
		t.Fatal("GET /health is not registered")
	}
	if !hasV1Health {
		t.Fatal("GET /api/v1/health is not registered")
	}
}

func TestCORSPreflightAllowsWorkspaceHeader(t *testing.T) {
	const origin = "https://construct.rizalanggoro.my.id"
	app := New(nil, config.Config{AllowedOrigins: origin})

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/workspaces", nil)
	req.Header.Set("Origin", origin)
	req.Header.Set("Access-Control-Request-Method", http.MethodGet)
	req.Header.Set("Access-Control-Request-Headers", "x-workspace-id")

	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("preflight request failed: %v", err)
	}
	defer res.Body.Close()

	allowed := strings.ToLower(res.Header.Get("Access-Control-Allow-Headers"))
	if !strings.Contains(allowed, "x-workspace-id") {
		t.Fatalf("X-Workspace-ID is not allowed by CORS, got %q", allowed)
	}
}
