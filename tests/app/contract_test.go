package app_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"fiber-core-rest/internal/user"
	"fiber-core-rest/tests/testutil"
)

func TestHTTPContract(t *testing.T) {
	store := user.NewMemory()
	application := testutil.NewApp(store)

	var registered struct {
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
	}
	status, raw := testutil.Do(t, application, http.MethodPost, "/auth/register", "", `{"name":"Ada","username":"Ada","password":"long-enough"}`)
	if status != http.StatusCreated {
		t.Fatalf("register status %d body %s", status, raw)
	}
	if err := json.Unmarshal([]byte(raw), &registered); err != nil {
		t.Fatal(err)
	}

	status, raw = testutil.Do(t, application, http.MethodGet, "/user/me", registered.AccessToken, "")
	if status != http.StatusOK {
		t.Fatalf("me status %d body %s", status, raw)
	}
	var me map[string]any
	testutil.MustJSON(t, raw, &me)
	if me["username"] != "ada" || me["role"] != "Member" || me["passwordHash"] != nil {
		t.Fatalf("me = %s", raw)
	}

	status, raw = testutil.Do(t, application, http.MethodGet, "/user", registered.AccessToken, "")
	testutil.AssertDomain(t, status, raw, http.StatusForbidden, "AuthModule", 2)

	status, raw = testutil.Do(t, application, http.MethodPost, "/auth/logIn", "", `{"username":"ada","password":"long-enough","role":"Admin"}`)
	if status != http.StatusBadRequest || !bytes.Contains([]byte(raw), []byte("should not exist")) {
		t.Fatalf("unknown field status %d body %s", status, raw)
	}

	status, raw = testutil.Do(t, application, http.MethodPost, "/auth/logIn", "", "{\"username\":\"ada\x00\",\"password\":\"x\"}")
	testutil.AssertDomain(t, status, raw, http.StatusBadRequest, "AppModule", 1)

	status, raw = testutil.Do(t, application, http.MethodGet, "/health", "", "")
	if status != http.StatusOK {
		t.Fatalf("health %d %s", status, raw)
	}
	var healthBody map[string]any
	testutil.MustJSON(t, raw, &healthBody)
	if healthBody["status"] != "ok" || healthBody["database"] != "ok" || healthBody["timestamp"] == "" {
		t.Fatalf("health body %s", raw)
	}

	if _, err := store.Create(t.Context(), user.CreateInput{
		Name: "Root", Username: "root", PasswordHash: "h:admin-pass", Role: user.RoleAdmin,
	}); err != nil {
		t.Fatal(err)
	}
	status, raw = testutil.Do(t, application, http.MethodPost, "/auth/logIn", "", `{"username":"root","password":"admin-pass"}`)
	if status != http.StatusCreated {
		t.Fatalf("admin login %d %s", status, raw)
	}
	var admin struct {
		AccessToken string `json:"accessToken"`
	}
	testutil.MustJSON(t, raw, &admin)
	status, raw = testutil.Do(t, application, http.MethodGet, "/user?role=Member&take=10", admin.AccessToken, "")
	if status != http.StatusOK || !bytes.Contains([]byte(raw), []byte(`"username":"ada"`)) {
		t.Fatalf("list %d %s", status, raw)
	}

	status, raw = testutil.Do(t, application, http.MethodPost, "/auth/refreshToken", "", `{"refreshToken":"`+registered.RefreshToken+`"}`)
	if status != http.StatusCreated {
		t.Fatalf("refresh %d %s", status, raw)
	}
	status, raw = testutil.Do(t, application, http.MethodPost, "/auth/refreshToken", "", `{"refreshToken":"`+registered.AccessToken+`"}`)
	testutil.AssertDomain(t, status, raw, http.StatusUnauthorized, "AuthModule", 6)
}
