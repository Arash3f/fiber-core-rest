//go:build smoke

package smoke_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"
)

func baseURL(t *testing.T) string {
	t.Helper()
	url := os.Getenv("BASE_URL")
	if url == "" {
		url = "http://127.0.0.1:3010"
	}
	return url
}

func waitReachable(t *testing.T, url string) {
	t.Helper()
	client := &http.Client{Timeout: 2 * time.Second}
	deadline := time.Now().Add(5 * time.Second)
	for {
		resp, err := client.Get(url + "/health")
		if err == nil {
			resp.Body.Close()
			return
		}
		if time.Now().After(deadline) {
			if os.Getenv("BASE_URL") != "" {
				t.Fatalf("API not reachable at %s: %v", url, err)
			}
			t.Skipf("API not reachable at %s: %v", url, err)
		}
		time.Sleep(250 * time.Millisecond)
	}
}

func TestHealth(t *testing.T) {
	url := baseURL(t)
	waitReachable(t, url)

	resp, err := http.Get(url + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health %d %s", resp.StatusCode, body)
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatal(err)
	}
	if payload["status"] != "ok" {
		t.Fatalf("health body %s", body)
	}
}

func TestRegisterSmoke(t *testing.T) {
	url := baseURL(t)
	waitReachable(t, url)

	username := fmt.Sprintf("smoke_%d", time.Now().UnixNano())
	payload := fmt.Sprintf(`{"name":"Smoke","username":%q,"password":"long-enough"}`, username)
	resp, err := http.Post(url+"/auth/register", "application/json", bytes.NewBufferString(payload))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register %d %s", resp.StatusCode, body)
	}
	var tokens map[string]any
	if err := json.Unmarshal(body, &tokens); err != nil {
		t.Fatal(err)
	}
	if tokens["accessToken"] == nil || tokens["refreshToken"] == nil {
		t.Fatalf("tokens %s", body)
	}
}
