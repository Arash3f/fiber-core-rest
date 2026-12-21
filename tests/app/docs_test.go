package app_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fiber-core-rest/internal/user"
	"fiber-core-rest/tests/testutil"
)

func TestSwaggerDocsOutsideProduction(t *testing.T) {
	application := testutil.NewApp(user.NewMemory())

	docsReq := httptest.NewRequest(http.MethodGet, "/docs", nil)
	docsRes, err := application.Test(docsReq)
	if err != nil {
		t.Fatal(err)
	}
	defer docsRes.Body.Close()
	if docsRes.StatusCode != http.StatusOK {
		t.Fatalf("docs status=%d", docsRes.StatusCode)
	}
	body, err := io.ReadAll(docsRes.Body)
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("docs json: %v body=%s", err, body)
	}
	if payload["openapi"] == nil && payload["swagger"] == nil {
		t.Fatalf("missing openapi/swagger key: %v", payload)
	}
	paths, _ := payload["paths"].(map[string]any)
	if paths["/health"] == nil {
		t.Fatalf("expected /health in paths, got %v", paths)
	}

	uiReq := httptest.NewRequest(http.MethodGet, "/api_docs", nil)
	uiRes, err := application.Test(uiReq)
	if err != nil {
		t.Fatal(err)
	}
	defer uiRes.Body.Close()
	if uiRes.StatusCode != http.StatusOK {
		// fiber-swagger often serves under /api_docs/index.html
		uiReq = httptest.NewRequest(http.MethodGet, "/api_docs/index.html", nil)
		uiRes, err = application.Test(uiReq)
		if err != nil {
			t.Fatal(err)
		}
		defer uiRes.Body.Close()
	}
	if uiRes.StatusCode != http.StatusOK {
		t.Fatalf("api_docs status=%d", uiRes.StatusCode)
	}
	uiBody, err := io.ReadAll(uiRes.Body)
	if err != nil {
		t.Fatal(err)
	}
	lower := strings.ToLower(string(uiBody))
	if !strings.Contains(lower, "swagger") {
		t.Fatalf("api_docs body missing swagger ui markers")
	}
}
