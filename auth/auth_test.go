package auth

import (
	"os"
	"testing"
)

func TestPasswordRoundTrip(t *testing.T) {
	hash, err := PassHash("correct-horse-battery-staple")
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckPass(hash, "correct-horse-battery-staple"); err != nil {
		t.Fatalf("correct password rejected: %v", err)
	}
	if err := CheckPass(hash, "wrong-password"); err == nil {
		t.Fatal("wrong password accepted")
	}
}

func TestTokenRoundTrip(t *testing.T) {
	oldSecret := os.Getenv("JWT_SECRET")
	t.Cleanup(func() { _ = os.Setenv("JWT_SECRET", oldSecret) })
	_ = os.Setenv("JWT_SECRET", "test-secret-that-is-at-least-32-characters")

	user := &User{ID: "user-id", OrganizationID: "organization-id"}
	rawToken, err := GenerateToken(user)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := ParseToken(rawToken)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != user.ID || claims.OrganizationID != user.OrganizationID {
		t.Fatalf("unexpected claims: %#v", claims)
	}
}

func TestTokenRequiresStrongSecret(t *testing.T) {
	oldSecret := os.Getenv("JWT_SECRET")
	t.Cleanup(func() { _ = os.Setenv("JWT_SECRET", oldSecret) })
	_ = os.Setenv("JWT_SECRET", "short")

	_, err := GenerateToken(&User{ID: "user-id", OrganizationID: "organization-id"})
	if err == nil {
		t.Fatal("expected weak secret to be rejected")
	}
}
