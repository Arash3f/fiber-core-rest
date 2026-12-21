package testutil

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

// Do issues an HTTP request against a Fiber app under test.
func Do(t *testing.T, application *fiber.App, method, path, bearer, body string) (int, string) {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = bytes.NewBufferString(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	}
	if bearer != "" {
		req.Header.Set(fiber.HeaderAuthorization, "Bearer "+bearer)
	}
	resp, err := application.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(payload)
}

// AssertDomain checks status and the Nest-style domain error envelope.
func AssertDomain(t *testing.T, status int, raw string, wantStatus int, module string, code int) {
	t.Helper()
	if status != wantStatus {
		t.Fatalf("status %d body %s", status, raw)
	}
	var body map[string]any
	MustJSON(t, raw, &body)
	if body["module"] != module || int(body["code"].(float64)) != code {
		t.Fatalf("body %s", raw)
	}
}

// MustJSON unmarshals JSON or fails the test.
func MustJSON(t *testing.T, raw string, dst any) {
	t.Helper()
	if err := json.Unmarshal([]byte(raw), dst); err != nil {
		t.Fatalf("json %s: %v", raw, err)
	}
}
