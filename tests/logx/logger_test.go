package logx_test

import (
	"testing"

	"fiber-core-rest/internal/logx"
)

func TestSanitizeRedactsPassword(t *testing.T) {
	got := logx.Sanitize([]byte(`{"username":"ada","password":"secret"}`)).(map[string]any)
	if got["password"] != "[REDACTED]" || got["username"] != "ada" {
		t.Fatalf("%v", got)
	}
}

func TestSanitizeOmitsMalformedJSON(t *testing.T) {
	body := []byte(`{"password":"secret"`)
	got, ok := logx.Sanitize(body).(map[string]any)
	if !ok || len(got) != 2 || got["omitted"] != true || got["originalLength"] != len(body) {
		t.Fatal("expected metadata only for malformed JSON")
	}
}

func TestNaturalAuth401(t *testing.T) {
	if !logx.Natural("AuthModule", "/auth/refreshToken", "user refreshtoken is incorrect", 401, "api_docs") {
		t.Fatal("expected natural")
	}
	if logx.Natural("UserModule", "/user", "Username is duplicate", 400, "api_docs") {
		t.Fatal("validation must be unnatural")
	}
	if !logx.Natural("AppModule", "/api_docs/index.html", "Cannot GET /api_docs/index.html", 404, "api_docs") {
		t.Fatal("swagger 404 should be natural")
	}
}
