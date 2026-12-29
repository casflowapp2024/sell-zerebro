package crypto

import (
	"strings"
	"testing"

	"zerebro/internal/enums"
)

func TestAESGCMCipher_RoundTrip(t *testing.T) {
	c := NewAESGCMCipher("super-secret-master-key")
	plain := "EAAJTestPermanentMetaAccessToken12345"

	enc1, err := c.Encrypt(plain)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}
	if !strings.HasPrefix(enc1, enums.EncryptedValuePrefix) {
		t.Fatalf("expected encrypted prefix, got %q", enc1)
	}
	if enc1 == plain {
		t.Fatal("ciphertext must not equal plaintext")
	}

	enc2, err := c.Encrypt(plain)
	if err != nil {
		t.Fatalf("second Encrypt failed: %v", err)
	}
	if enc1 == enc2 {
		t.Fatal("expected random nonces to produce distinct ciphertexts")
	}

	dec, err := c.Decrypt(enc1)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}
	if dec != plain {
		t.Fatalf("expected %q, got %q", plain, dec)
	}
}

func TestAESGCMCipher_WrongKeyFails(t *testing.T) {
	c1 := NewAESGCMCipher("key-one")
	c2 := NewAESGCMCipher("key-two")

	enc, err := c1.Encrypt("secret-token")
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}
	if _, err := c2.Decrypt(enc); err == nil {
		t.Fatal("expected decryption with wrong key to fail")
	}
}

func TestAESGCMCipher_PlaintextBackwardsCompat(t *testing.T) {
	c := NewAESGCMCipher("key-one")
	dec, err := c.Decrypt("legacy-plain-token")
	if err != nil {
		t.Fatalf("unexpected error on legacy plaintext: %v", err)
	}
	if dec != "legacy-plain-token" {
		t.Fatalf("expected legacy-plain-token, got %q", dec)
	}
}
