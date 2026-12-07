package auth

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestBcryptHasher(t *testing.T) {
	hasher := NewBcryptHasher()

	t.Run("hash and compare succeed and salt differs across calls", func(t *testing.T) {
		h1, err := hasher.Hash("my-secret-password")
		if err != nil {
			t.Fatalf("Hash failed: %v", err)
		}
		h2, err := hasher.Hash("my-secret-password")
		if err != nil {
			t.Fatalf("second Hash failed: %v", err)
		}
		if h1 == h2 {
			t.Fatal("expected distinct salted hashes")
		}
		if err := hasher.Compare(h1, "my-secret-password"); err != nil {
			t.Fatalf("expected Compare to succeed, got %v", err)
		}
		if err := hasher.Compare(h1, "wrong-password"); err == nil {
			t.Fatal("expected Compare to fail for wrong password")
		}
	})

	t.Run("password longer than 72 bytes returns bcrypt.ErrPasswordTooLong", func(t *testing.T) {
		_, err := hasher.Hash(strings.Repeat("a", 73))
		if !errors.Is(err, bcrypt.ErrPasswordTooLong) {
			t.Fatalf("expected ErrPasswordTooLong, got %v", err)
		}
	})

	t.Run("malformed hash fails Compare", func(t *testing.T) {
		if err := hasher.Compare("not-a-bcrypt-hash", "password"); err == nil {
			t.Fatal("expected error for malformed hash")
		}
	})
}
