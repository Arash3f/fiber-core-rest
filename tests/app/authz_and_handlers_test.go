package app_test

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"fiber-core-rest/internal/user"
	"fiber-core-rest/tests/testutil"
)

func TestAuthzMatrix(t *testing.T) {
	t.Parallel()

	store := user.NewMemory()
	application := testutil.NewApp(store)

	member, err := store.Create(t.Context(), user.CreateInput{
		Name: "Member", Username: "member", PasswordHash: "h:member-pass", Role: user.RoleMember,
	})
	if err != nil {
		t.Fatal(err)
	}
	admin, err := store.Create(t.Context(), user.CreateInput{
		Name: "Admin", Username: "admin", PasswordHash: "h:admin-pass", Role: user.RoleAdmin,
	})
	if err != nil {
		t.Fatal(err)
	}
	inactiveMember, err := store.Create(t.Context(), user.CreateInput{
		Name: "Inactive", Username: "inactive", PasswordHash: "h:inactive-pass", Role: user.RoleMember,
	})
	if err != nil {
		t.Fatal(err)
	}

	login := func(username, password string) (string, string) {
		t.Helper()
		status, raw := testutil.Do(t, application, http.MethodPost, "/auth/logIn", "",
			fmt.Sprintf(`{"username":%q,"password":%q}`, username, password))
		if status != http.StatusCreated {
			t.Fatalf("login %s: status %d body %s", username, status, raw)
		}
		var tokens struct {
			AccessToken  string `json:"accessToken"`
			RefreshToken string `json:"refreshToken"`
		}
		testutil.MustJSON(t, raw, &tokens)
		return tokens.AccessToken, tokens.RefreshToken
	}

	memberAccess, memberRefresh := login("member", "member-pass")
	adminAccess, _ := login("admin", "admin-pass")
	inactiveAccess, _ := login("inactive", "inactive-pass")
	if err := store.Deactivate(t.Context(), inactiveMember.ID); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name       string
		method     string
		path       string
		token      string
		body       string
		wantStatus int
	}{
		{name: "anon get me", method: http.MethodGet, path: "/user/me", wantStatus: http.StatusUnauthorized},
		{name: "refresh token as bearer", method: http.MethodGet, path: "/user/me", token: memberRefresh, wantStatus: http.StatusUnauthorized},
		{name: "inactive user get me", method: http.MethodGet, path: "/user/me", token: inactiveAccess, wantStatus: http.StatusUnauthorized},
		{name: "member get me", method: http.MethodGet, path: "/user/me", token: memberAccess, wantStatus: http.StatusOK},
		{name: "anon list users", method: http.MethodGet, path: "/user", wantStatus: http.StatusUnauthorized},
		{name: "member list users", method: http.MethodGet, path: "/user", token: memberAccess, wantStatus: http.StatusForbidden},
		{name: "admin list users", method: http.MethodGet, path: "/user", token: adminAccess, wantStatus: http.StatusOK},
		{name: "member create user", method: http.MethodPost, path: "/user/createUser", token: memberAccess, body: `{}`, wantStatus: http.StatusForbidden},
		{name: "member delete user", method: http.MethodDelete, path: "/user/" + member.ID, token: memberAccess, wantStatus: http.StatusForbidden},
		{name: "member change other password", method: http.MethodPatch, path: "/auth/changePassword", token: memberAccess, body: `{}`, wantStatus: http.StatusForbidden},
		{name: "admin self check", method: http.MethodGet, path: "/user/me", token: adminAccess, wantStatus: http.StatusOK},
	}

	_ = admin
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			status, raw := testutil.Do(t, application, tc.method, tc.path, tc.token, tc.body)
			if status != tc.wantStatus {
				t.Fatalf("status=%d want=%d body=%s", status, tc.wantStatus, raw)
			}
		})
	}
}

func TestAuthAndUserHandlersLifecycle(t *testing.T) {
	t.Parallel()

	store := user.NewMemory()
	application := testutil.NewApp(store)

	if _, err := store.Create(t.Context(), user.CreateInput{
		Name: "Root", Username: "root", PasswordHash: "h:root-pass", Role: user.RoleAdmin,
	}); err != nil {
		t.Fatal(err)
	}

	// Login rejects overly long password (DoS cap).
	longPass := strings.Repeat("a", 129)
	status, raw := testutil.Do(t, application, http.MethodPost, "/auth/logIn", "",
		fmt.Sprintf(`{"username":"root","password":%q}`, longPass))
	if status != http.StatusBadRequest {
		t.Fatalf("long password status=%d body=%s", status, raw)
	}

	// Admin login.
	status, raw = testutil.Do(t, application, http.MethodPost, "/auth/logIn", "",
		`{"username":"root","password":"root-pass"}`)
	if status != http.StatusCreated {
		t.Fatalf("admin login status=%d body=%s", status, raw)
	}
	var adminTokens struct {
		AccessToken string `json:"accessToken"`
	}
	testutil.MustJSON(t, raw, &adminTokens)

	// Admin creates a member.
	status, raw = testutil.Do(t, application, http.MethodPost, "/user/createUser", adminTokens.AccessToken,
		`{"name":"Bob","username":"Bob","password":"password123","role":"Member"}`)
	if status != http.StatusCreated {
		t.Fatalf("createUser status=%d body=%s", status, raw)
	}
	var created struct {
		ID string `json:"id"`
	}
	testutil.MustJSON(t, raw, &created)

	// Sort by passwordHash is rejected.
	status, raw = testutil.Do(t, application, http.MethodGet, "/user?sortField=passwordHash", adminTokens.AccessToken, "")
	if status != http.StatusBadRequest {
		t.Fatalf("sort passwordHash status=%d body=%s", status, raw)
	}

	// Admin updates user.
	status, raw = testutil.Do(t, application, http.MethodPost, "/user/updateUser", adminTokens.AccessToken,
		fmt.Sprintf(`{"where":{"id":%q},"data":{"name":"Bobby"}}`, created.ID))
	if status != http.StatusCreated || !strings.Contains(raw, `"name":"Bobby"`) {
		t.Fatalf("updateUser status=%d body=%s", status, raw)
	}

	// Admin changes user's password.
	status, raw = testutil.Do(t, application, http.MethodPatch, "/auth/changePassword", adminTokens.AccessToken,
		fmt.Sprintf(`{"where":{"id":%q},"data":{"newPassword":"newpassword123"}}`, created.ID))
	if status != http.StatusOK {
		t.Fatalf("changePassword status=%d body=%s", status, raw)
	}

	// Member logs in with new password, updates own profile, changes own password, and logs out.
	status, raw = testutil.Do(t, application, http.MethodPost, "/auth/logIn", "",
		`{"username":"bob","password":"newpassword123"}`)
	if status != http.StatusCreated {
		t.Fatalf("bob login status=%d body=%s", status, raw)
	}
	var bobTokens struct {
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
	}
	testutil.MustJSON(t, raw, &bobTokens)

	status, raw = testutil.Do(t, application, http.MethodPost, "/user/updateMe", bobTokens.AccessToken, `{"name":"Bob Self"}`)
	if status != http.StatusCreated || !strings.Contains(raw, `"name":"Bob Self"`) {
		t.Fatalf("updateMe status=%d body=%s", status, raw)
	}

	status, raw = testutil.Do(t, application, http.MethodPatch, "/auth/changeMyPassword", bobTokens.AccessToken,
		`{"currentPassword":"newpassword123","newPassword":"brandnewpass123"}`)
	if status != http.StatusOK {
		t.Fatalf("changeMyPassword status=%d body=%s", status, raw)
	}

	status, raw = testutil.Do(t, application, http.MethodPost, "/auth/logout", bobTokens.AccessToken, "")
	if status != http.StatusCreated {
		t.Fatalf("logout status=%d body=%s", status, raw)
	}

	// Admin soft-deletes member.
	status, raw = testutil.Do(t, application, http.MethodDelete, "/user/"+created.ID, adminTokens.AccessToken, "")
	if status != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", status, raw)
	}
}

func TestConcurrentRefreshRotationAtomic(t *testing.T) {
	t.Parallel()

	store := user.NewMemory()
	application := testutil.NewApp(store)

	status, raw := testutil.Do(t, application, http.MethodPost, "/auth/register", "",
		`{"name":"Race","username":"race","password":"long-enough"}`)
	if status != http.StatusCreated {
		t.Fatalf("register status=%d body=%s", status, raw)
	}
	var tokens struct {
		RefreshToken string `json:"refreshToken"`
	}
	testutil.MustJSON(t, raw, &tokens)

	const workers = 6
	var wg sync.WaitGroup
	results := make(chan int, workers)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			st, _ := testutil.Do(t, application, http.MethodPost, "/auth/refreshToken", "",
				fmt.Sprintf(`{"refreshToken":%q}`, tokens.RefreshToken))
			results <- st
		}()
	}
	wg.Wait()
	close(results)

	succeeded := 0
	for st := range results {
		if st == http.StatusCreated {
			succeeded++
		}
	}
	if succeeded != 1 {
		t.Fatalf("expected exactly 1 concurrent refresh to succeed, got %d", succeeded)
	}
}
