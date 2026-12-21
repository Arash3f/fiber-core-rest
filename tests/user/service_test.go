package user_test

import (
	"context"
	"errors"
	"testing"

	"fiber-core-rest/internal/user"
	"fiber-core-rest/tests/testutil"
)

func TestCreateDuplicateUsername(t *testing.T) {
	store := user.NewMemory()
	svc := user.NewService(store, testutil.PlainHash{})
	ctx := context.Background()

	if _, err := svc.Create(ctx, "Ada", "Ada", "long-enough", user.RoleMember); err != nil {
		t.Fatal(err)
	}
	_, err := svc.Create(ctx, "Other", "ada", "long-enough", user.RoleMember)
	if !errors.Is(err, user.UsernameIsDuplicated) {
		t.Fatalf("got %v want UsernameIsDuplicated", err)
	}
}

func TestDeleteDeactivatesUser(t *testing.T) {
	store := user.NewMemory()
	svc := user.NewService(store, testutil.PlainHash{})
	ctx := context.Background()

	created, err := svc.Create(ctx, "Ada", "ada", "long-enough", user.RoleMember)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	row, err := store.FindByID(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if row.Active {
		t.Fatal("expected inactive after delete")
	}
	if row.RefreshTokenHash != nil {
		t.Fatal("expected refresh hash cleared")
	}
}

func TestDeleteMissingUser(t *testing.T) {
	store := user.NewMemory()
	svc := user.NewService(store, testutil.PlainHash{})
	err := svc.Delete(context.Background(), user.NewID())
	if !errors.Is(err, user.UserNotFound) {
		t.Fatalf("got %v want UserNotFound", err)
	}
}
