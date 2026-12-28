
package chunking

import (
	"bytes"
	"math/rand"
	"testing"
	"fmt"

	"github.com/zeebo/blake3"
)

func testChunker(t *testing.T) *Chunker {
	t.Helper()

	c, err := New(Config{
		MinSize: 256,
		AvgSize: 1024,
		MaxSize: 4096,
	})

	if err != nil {
		t.Fatal(err)
	}

	return c
}

func TestSplitEmptyContent(t *testing.T) {
	c := testChunker(t)

	chunks := c.Split(nil)

	if len(chunks) != 0 {
		t.Fatalf("expected no chunks, got %d", len(chunks))
	}
}

func TestSplitReconstructsOriginal(t *testing.T) {
	c := testChunker(t)

	content := make([]byte, 100_000)

	random := rand.New(rand.NewSource(42))
	_, _ = random.Read(content)

	chunks := c.Split(content)

	if len(chunks) == 0 {
		t.Fatal("expected chunks")
	}

	var reconstructed []byte

	for i, chunk := range chunks {
		if chunk.Index != i {
			t.Fatalf("unexpected chunk index at %d", i)
		}

		if chunk.Size != len(chunk.Data) {
			t.Fatal("chunk size mismatch")
		}

		if chunk.Size > c.config.MaxSize {
			t.Fatal("chunk exceeds maximum size")
		}

		if i < len(chunks)-1 && chunk.Size < c.config.MinSize {
			t.Fatal("non-final chunk is smaller than minimum")
		}

		reconstructed = append(reconstructed, chunk.Data...)
	}

	if !bytes.Equal(content, reconstructed) {
		t.Fatal("reconstructed content differs from original")
	}
}

func TestChunkHashes(t *testing.T) {
	c := testChunker(t)

	content := bytes.Repeat([]byte("flux"), 5000)
	chunks := c.Split(content)

	for _, chunk := range chunks {
		expected := blake3.Sum256(chunk.Data)

		if chunk.Hash !=
			fmt.Sprintf("%x", expected) {
			t.Fatal("chunk hash mismatch")
		}
	}
}

func TestDeterministicChunking(t *testing.T) {
	c := testChunker(t)

	content := bytes.Repeat([]byte("flux-storage"), 10000)

	first := c.Split(content)
	second := c.Split(content)

	if len(first) != len(second) {
		t.Fatal("chunk counts differ")
	}

	for i := range first {
		if first[i].Hash != second[i].Hash {
			t.Fatalf("chunk %d differs", i)
		}
	}
}

func TestInvalidConfiguration(t *testing.T) {
	_, err := New(Config{
		MinSize: 4096,
		AvgSize: 1024,
		MaxSize: 8192,
	})

	if err == nil {
		t.Fatal("expected invalid configuration error")
	}
}
