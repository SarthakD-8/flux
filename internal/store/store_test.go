package store

import (
	"bytes"
	"context"
	"testing"
)

func TestPutAndGet(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	ctx := context.Background()
	original := []byte("Flux content-addressed storage test")

	info, reused, err := s.Put(ctx, original)
	if err != nil {
		t.Fatal(err)
	}

	if reused {
		t.Fatal("first insertion should not be a reuse")
	}

	retrieved, err := s.Get(ctx, info.Hash)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(original, retrieved) {
		t.Fatal("retrieved content differs from original")
	}
}

func TestDeduplication(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	ctx := context.Background()
	content := []byte("This content should only be stored once")

	first, reused, err := s.Put(ctx, content)
	if err != nil {
		t.Fatal(err)
	}

	if reused {
		t.Fatal("first insertion unexpectedly reused content")
	}

	second, reused, err := s.Put(ctx, content)
	if err != nil {
		t.Fatal(err)
	}

	if !reused {
		t.Fatal("second insertion should reuse existing content")
	}

	if first.Hash != second.Hash {
		t.Fatal("identical content generated different hashes")
	}

	stats, err := s.GetStats(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if stats.ObjectCount != 1 {
		t.Fatalf("expected 1 object, got %d", stats.ObjectCount)
	}
}

func TestDifferentContentCreatesDifferentObjects(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	ctx := context.Background()

	first, _, err := s.Put(ctx, []byte("Application A"))
	if err != nil {
		t.Fatal(err)
	}

	second, _, err := s.Put(ctx, []byte("Application B"))
	if err != nil {
		t.Fatal(err)
	}

	if first.Hash == second.Hash {
		t.Fatal("different content generated identical hashes")
	}

	stats, err := s.GetStats(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if stats.ObjectCount != 2 {
		t.Fatalf("expected 2 objects, got %d", stats.ObjectCount)
	}
}

func TestInvalidHash(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	_, err = s.Get(context.Background(), "invalid-hash")

	if err == nil {
		t.Fatal("expected invalid hash error")
	}
}
