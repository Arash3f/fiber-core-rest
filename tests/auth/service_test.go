package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"fiber-core-rest/internal/auth"
	"fiber-core-rest/internal/user"
	"fiber-core-rest/tests/testutil"
)

func TestLogInRejectsInactiveBeforePassword(t *testing.T) {
	store := user.NewMemory()
	svc := auth.NewService(store, testutil.PlainHash{}, testutil.NewTokens(time.Minute, time.Hour))
	created, err := store.Create(context.Background(), user.CreateInput{
		Name: "Ada", Username: "Ada", PasswordHash: "hash:secret", Role: user.RoleMember,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Deactivate(context.Background(), created.ID); err != nil {
		t.Fatal(err)
	}
	_, err = svc.LogIn(context.Background(), "ADA", "secret")
	if !errors.Is(err, auth.InactiveUser) {
		t.Fatalf("got %v", err)
	}
}

func TestRegisterForcesMemberAndRotatesRefresh(t *testing.T) {
	store := user.NewMemory()
	svc := auth.NewService(store, testutil.PlainHash{}, testutil.NewTokens(time.Minute, time.Hour))
	tokens, err := svc.Register(context.Background(), "Grace", "Grace", "long-enough")
	if err != nil {
		t.Fatal(err)
	}
	account, err := store.FindByUsername(context.Background(), "grace")
	if err != nil {
		t.Fatal(err)
	}
	if account.Role != user.RoleMember || account.RefreshTokenHash == nil {
		t.Fatalf("account = %+v", account)
	}
	next, err := svc.Refresh(context.Background(), tokens.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Refresh(context.Background(), tokens.RefreshToken); !errors.Is(err, auth.InValidRefreshToken) {
		t.Fatalf("old refresh token still worked: %v", err)
	}
	if _, err := svc.Refresh(context.Background(), next.AccessToken); !errors.Is(err, auth.InValidRefreshToken) {
		t.Fatalf("access token was refreshed: %v", err)
	}
}

func TestDuplicateUsername(t *testing.T) {
	store := user.NewMemory()
	svc := auth.NewService(store, testutil.PlainHash{}, testutil.NewTokens(time.Minute, time.Hour))
	if _, err := svc.Register(context.Background(), "A", "same", "long-enough"); err != nil {
		t.Fatal(err)
	}
	_, err := svc.Register(context.Background(), "B", "Same", "long-enough")
	if !errors.Is(err, user.UsernameIsDuplicated) {
		t.Fatalf("got %v", err)
	}
}
