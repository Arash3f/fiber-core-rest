package token_test

import (
	"testing"
	"time"

	"fiber-core-rest/internal/token"
	"fiber-core-rest/tests/testutil"
)

func TestAccessTokenIsNotARefreshToken(t *testing.T) {
	svc := testutil.NewTokens(time.Minute, 2*time.Minute)
	access, err := svc.SignAccess("user-1", "ada")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Parse(access, token.TypeAccess); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Parse(access, token.TypeRefresh); err == nil {
		t.Fatal("access token was accepted as refresh")
	}

	refresh, err := svc.SignRefresh("user-1", "ada")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Parse(refresh, token.TypeAccess); err == nil {
		t.Fatal("refresh token was accepted as access")
	}
}

func TestRejectsWrongSecret(t *testing.T) {
	signed, err := token.New(testutil.JWTSecret, 60, 120).SignAccess("user-1", "ada")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := token.New("fedcba9876543210", time.Minute, 2*time.Minute).Parse(signed, token.TypeAccess); err == nil {
		t.Fatal("accepted a token signed with another secret")
	}
}
