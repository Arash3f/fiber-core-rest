//go:build integration

package integration_test

import (
	"context"
	"errors"
	"testing"

	"fiber-core-rest/internal/user"
	"fiber-core-rest/tests/testutil"
)

func TestPostgresCreateAndFind(t *testing.T) {
	store, _ := testutil.NewPostgresStore(t)
	ctx := context.Background()

	created, err := store.Create(ctx, user.CreateInput{
		Name: "Ada", Username: "Ada", PasswordHash: "hash:secret", Role: user.RoleMember,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Username != "ada" || !created.Active || created.Role != user.RoleMember {
		t.Fatalf("created = %+v", created)
	}

	byID, err := store.FindByID(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if byID.ID != created.ID {
		t.Fatalf("FindByID = %+v", byID)
	}

	byName, err := store.FindByUsername(ctx, "ada")
	if err != nil {
		t.Fatal(err)
	}
	if byName.ID != created.ID {
		t.Fatalf("FindByUsername = %+v", byName)
	}
}

func TestPostgresDuplicateUsername(t *testing.T) {
	store, _ := testutil.NewPostgresStore(t)
	ctx := context.Background()

	if _, err := store.Create(ctx, user.CreateInput{
		Name: "A", Username: "dup", PasswordHash: "h", Role: user.RoleMember,
	}); err != nil {
		t.Fatal(err)
	}
	_, err := store.Create(ctx, user.CreateInput{
		Name: "B", Username: "DUP", PasswordHash: "h", Role: user.RoleMember,
	})
	if !errors.Is(err, user.ErrDuplicateUsername) {
		t.Fatalf("got %v want ErrDuplicateUsername", err)
	}
}

func TestPostgresUpdateProfileAndList(t *testing.T) {
	store, _ := testutil.NewPostgresStore(t)
	ctx := context.Background()

	member, err := store.Create(ctx, user.CreateInput{
		Name: "Member", Username: "member1", PasswordHash: "h", Role: user.RoleMember,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Create(ctx, user.CreateInput{
		Name: "Admin", Username: "admin1", PasswordHash: "h", Role: user.RoleAdmin,
	}); err != nil {
		t.Fatal(err)
	}

	newName := "Renamed"
	updated, err := store.UpdateProfile(ctx, member.ID, user.ProfilePatch{Name: &newName})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Renamed" {
		t.Fatalf("updated = %+v", updated)
	}

	role := user.RoleMember
	count, rows, err := store.List(ctx, user.ListFilter{
		Role: &role, Take: 10, Skip: 0, SortDescending: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 || len(rows) != 1 || rows[0].Username != "member1" {
		t.Fatalf("list count=%d rows=%v", count, rows)
	}
}

func TestPostgresPasswordRefreshAndDeactivate(t *testing.T) {
	store, _ := testutil.NewPostgresStore(t)
	ctx := context.Background()

	created, err := store.Create(ctx, user.CreateInput{
		Name: "Ada", Username: "ada", PasswordHash: "old", Role: user.RoleMember,
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := store.ReplacePassword(ctx, created.ID, "new-hash"); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveRefreshToken(ctx, created.ID, "refresh-hash"); err != nil {
		t.Fatal(err)
	}
	row, err := store.FindByID(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if row.PasswordHash != "new-hash" || row.RefreshTokenHash == nil || *row.RefreshTokenHash != "refresh-hash" {
		t.Fatalf("after tokens = %+v", row)
	}

	if err := store.ClearRefreshToken(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.Deactivate(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	row, err = store.FindByID(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if row.Active || row.RefreshTokenHash != nil {
		t.Fatalf("after deactivate = %+v", row)
	}
}

func TestPostgresFindMissing(t *testing.T) {
	store, _ := testutil.NewPostgresStore(t)
	_, err := store.FindByID(context.Background(), user.NewID())
	if !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("got %v want ErrNotFound", err)
	}
}
