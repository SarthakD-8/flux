package hashing

import "testing"

func TestHash(t *testing.T) {
	content := []byte("Hello Flux")

	first := Hash(content)
	second := Hash(content)

	if first != second {
		t.Fatal("same content produced different hashes")
	}

	if len(first) != 64 {
		t.Fatalf("expected 64 hexadecimal characters, got %d", len(first))
	}
}

func TestVerify(t *testing.T) {
	content := []byte("Hello Flux")

	hash := Hash(content)

	if !Verify(content, hash) {
		t.Fatal("valid content failed verification")
	}

	if Verify([]byte("Different content"), hash) {
		t.Fatal("different content passed verification")
	}
}
