package diff

import (
	"testing"

	"github.com/SarthakD-8/flux/internal/store"
)

func testManifest(hashes ...string) store.FileManifest {
	manifest := store.FileManifest{
		Version:  "flux.file-manifest.v1",
		FileHash: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		Chunks:   make([]store.FileChunk, 0, len(hashes)),
	}

	var offset int64

	for i, hash := range hashes {
		manifest.Chunks = append(manifest.Chunks, store.FileChunk{
			Index:  i,
			Offset: offset,
			Size:   10,
			Hash:   hash,
		})

		offset += 10
	}

	manifest.Size = offset

	return manifest
}

func TestMerkleTreeDeterministic(t *testing.T) {
	manifest := testManifest(
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		"cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
	)

	first, err := BuildMerkleTree(manifest)
	if err != nil {
		t.Fatal(err)
	}

	second, err := BuildMerkleTree(manifest)
	if err != nil {
		t.Fatal(err)
	}

	if first.Root.Hash != second.Root.Hash {
		t.Fatal("identical manifests generated different Merkle roots")
	}
}

func TestMerkleTreeOrderSensitive(t *testing.T) {
	firstManifest := testManifest(
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
	)

	secondManifest := testManifest(
		"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	)

	first, err := BuildMerkleTree(firstManifest)
	if err != nil {
		t.Fatal(err)
	}

	second, err := BuildMerkleTree(secondManifest)
	if err != nil {
		t.Fatal(err)
	}

	if first.Root.Hash == second.Root.Hash {
		t.Fatal("reordered chunks should produce different Merkle roots")
	}
}

func TestMerkleTreeEmptyFile(t *testing.T) {
	manifest := testManifest()

	tree, err := BuildMerkleTree(manifest)
	if err != nil {
		t.Fatal(err)
	}

	if tree.Root == nil {
		t.Fatal("expected an empty-file root")
	}

	if len(tree.Leaves) != 0 {
		t.Fatal("empty file should not have leaves")
	}

	if tree.Root.Hash == "" {
		t.Fatal("empty-file root hash must not be empty")
	}
}

func TestMerkleTreeRejectsInvalidManifest(t *testing.T) {
	manifest := testManifest(
		"invalid",
	)

	if _, err := BuildMerkleTree(manifest); err == nil {
		t.Fatal("expected invalid chunk hash to be rejected")
	}
}
