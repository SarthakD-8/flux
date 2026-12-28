package store

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func TestPutFileAndGetFile(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	ctx := context.Background()

	content := bytes.Repeat(
		[]byte("Flux incremental container storage "),
		10000,
	)

	info, err := s.PutFile(ctx, content)
	if err != nil {
		t.Fatal(err)
	}

	if info.ChunkCount == 0 {
		t.Fatal("expected file to contain chunks")
	}

	reconstructed, err := s.GetFile(ctx, info.ManifestHash)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(content, reconstructed) {
		t.Fatal("reconstructed file differs from original")
	}
}

func TestPutEmptyFile(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	info, err := s.PutFile(context.Background(), []byte{})
	if err != nil {
		t.Fatal(err)
	}

	if info.Size != 0 {
		t.Fatalf("expected size 0, got %d", info.Size)
	}

	if info.ChunkCount != 0 {
		t.Fatalf("expected 0 chunks, got %d", info.ChunkCount)
	}

	result, err := s.GetFile(context.Background(), info.ManifestHash)
	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 0 {
		t.Fatalf("expected empty file, got %d bytes", len(result))
	}
}

func TestPutFileReusesUnchangedChunks(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	ctx := context.Background()

	// Large repeated regions give the chunker stable content
	// around the modified region.
	original := bytes.Repeat([]byte("A"), 2*1024*1024)

	first, err := s.PutFile(ctx, original)
	if err != nil {
		t.Fatal(err)
	}

	updated := append([]byte(nil), original...)

	// Change a small region in the middle.
	for i := 900 * 1024; i < 904*1024; i++ {
		updated[i] = 'B'
	}

	second, err := s.PutFile(ctx, updated)
	if err != nil {
		t.Fatal(err)
	}

	if second.ReusedChunks == 0 {
		t.Fatal("expected unchanged chunks to be reused")
	}

	if second.FileHash == first.FileHash {
		t.Fatal("modified file should have a different file hash")
	}

	reconstructed, err := s.GetFile(ctx, second.ManifestHash)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(updated, reconstructed) {
		t.Fatal("updated file reconstruction failed")
	}
}

func TestValidateFileManifest(t *testing.T) {
	manifest := FileManifest{
		Version:  fileManifestVersion,
		FileHash: "invalid",
		Size:     0,
		Chunks:   nil,
	}

	if err := validateFileManifest(manifest); err == nil {
		t.Fatal("expected invalid file hash to be rejected")
	}
}

func TestManifestRoundTrip(t *testing.T) {
	manifest := FileManifest{
		Version:  fileManifestVersion,
		FileHash: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		Size:     10,
		Chunks: []FileChunk{
			{
				Index:  0,
				Offset: 0,
				Size:   10,
				Hash:   "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
			},
		},
	}

	data, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}

	var decoded FileManifest
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}

	if err := validateFileManifest(decoded); err != nil {
		t.Fatalf("valid manifest rejected: %v", err)
	}
}
