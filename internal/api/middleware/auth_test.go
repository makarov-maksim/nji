package middleware

import (
	"context"
	"testing"

	"lp.ag-media.ru/internal/domain"
)

func TestUserFromContext_NilWhenEmpty(t *testing.T) {
	ctx := context.Background()
	user := UserFromContext(ctx)
	if user != nil {
		t.Fatalf("UserFromContext on empty context: expected nil, got %+v", user)
	}
}

func TestUserFromContext_NilWhenWrongType(t *testing.T) {
	// Store a string instead of *domain.User — should return nil.
	ctx := context.WithValue(context.Background(), userContextKey, "not-a-user")
	user := UserFromContext(ctx)
	if user != nil {
		t.Fatalf("UserFromContext with wrong type: expected nil, got %+v", user)
	}
}

func TestUserFromContext_ReturnsUser(t *testing.T) {
	want := &domain.User{
		ID:    "user-42",
		Email: "test@example.com",
		Role:  domain.RoleAdmin,
	}

	ctx := context.WithValue(context.Background(), userContextKey, want)
	got := UserFromContext(ctx)
	if got == nil {
		t.Fatal("UserFromContext: expected user, got nil")
	}
	if got.ID != want.ID {
		t.Fatalf("UserFromContext ID: got %q, want %q", got.ID, want.ID)
	}
	if got.Email != want.Email {
		t.Fatalf("UserFromContext Email: got %q, want %q", got.Email, want.Email)
	}
	if got.Role != want.Role {
		t.Fatalf("UserFromContext Role: got %q, want %q", got.Role, want.Role)
	}
}

func TestUserFromContext_PreservesAllFields(t *testing.T) {
	want := &domain.User{
		ID:    "user-99",
		Email: "admin@example.com",
		Role:  domain.RoleAdmin,
	}

	ctx := context.WithValue(context.Background(), userContextKey, want)
	got := UserFromContext(ctx)

	// Verify it is the exact same pointer.
	if got != want {
		t.Fatal("UserFromContext should return the same pointer that was stored")
	}
}
