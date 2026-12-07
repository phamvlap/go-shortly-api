package auth

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"testing"
)

func TestOpaqueTokenGenerator(t *testing.T) {
	gen := NewOpaqueTokenGenerator()

	t.Run("Generate produces 32-byte base64url token with matching SHA-256 hash", func(t *testing.T) {
		raw1, hash1, err := gen.Generate()
		if err != nil {
			t.Fatalf("Generate failed: %v", err)
		}
		decoded, err := base64.URLEncoding.DecodeString(raw1)
		if err != nil {
			t.Fatalf("invalid base64url token: %v", err)
		}
		if len(decoded) != OpaqueTokenLength {
			t.Fatalf("decoded length=%d, want %d", len(decoded), OpaqueTokenLength)
		}
		if len(hash1) != sha256.Size {
			t.Fatalf("hash length=%d, want %d", len(hash1), sha256.Size)
		}
		if !bytes.Equal(hash1, gen.Hash(raw1)) {
			t.Fatal("returned hash does not match Hash(raw)")
		}

		raw2, hash2, err := gen.Generate()
		if err != nil {
			t.Fatalf("second Generate failed: %v", err)
		}
		if raw1 == raw2 || bytes.Equal(hash1, hash2) {
			t.Fatal("expected distinct tokens across consecutive calls")
		}
	})

	t.Run("Hash is deterministic SHA-256", func(t *testing.T) {
		want := sha256.Sum256([]byte("known-token"))
		if got := gen.Hash("known-token"); !bytes.Equal(got, want[:]) {
			t.Fatalf("Hash mismatch: got %x, want %x", got, want)
		}

		emptyWant := sha256.Sum256(nil)
		if got := gen.Hash(""); !bytes.Equal(got, emptyWant[:]) {
			t.Fatalf("empty Hash mismatch: got %x, want %x", got, emptyWant)
		}
	})
}
