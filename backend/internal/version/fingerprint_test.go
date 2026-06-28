package version

import "testing"

func TestEncryptionKeyFingerprint(t *testing.T) {
	t.Parallel()

	key := []byte("01234567890123456789012345678901")
	got := EncryptionKeyFingerprint(key)
	if len(got) != 64 {
		t.Fatalf("fingerprint length: want 64 hex chars, got %d", len(got))
	}
	if got != EncryptionKeyFingerprint(key) {
		t.Fatal("fingerprint not deterministic")
	}
}
