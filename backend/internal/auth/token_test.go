package auth

import "testing"

func TestNewAPITokenRoundTrip(t *testing.T) {
	plaintext, prefix, hash, err := NewAPIToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(plaintext) <= len(APITokenPrefix)+16 {
		t.Fatalf("token too short: %q", plaintext)
	}
	if prefix != TokenPrefix(plaintext) {
		t.Fatalf("prefix mismatch: got %q want %q", prefix, TokenPrefix(plaintext))
	}
	ok, err := VerifyAPIToken(plaintext, hash)
	if err != nil || !ok {
		t.Fatalf("verify failed: ok=%v err=%v", ok, err)
	}
	ok, err = VerifyAPIToken(plaintext+"x", hash)
	if err != nil || ok {
		t.Fatalf("expected mismatch for wrong token")
	}
}

func TestNormalizeTokenScope(t *testing.T) {
	for _, scope := range []string{"read_only", "read_write"} {
		got, err := NormalizeTokenScope(scope)
		if err != nil || got != scope {
			t.Fatalf("scope %q: got %q err=%v", scope, got, err)
		}
	}
	if _, err := NormalizeTokenScope("admin"); err == nil {
		t.Fatal("expected error for invalid scope")
	}
}
