package diff

import (
	"math"
	"testing"
)

func TestCompareManifests(t *testing.T) {
	oldManifest := testManifest(
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		"cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
	)

	newManifest := testManifest(
		"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		"cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
		"dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd",
	)

	result, err := CompareManifests(oldManifest, newManifest)
	if err != nil {
		t.Fatal(err)
	}

	if result.ReusedChunks != 2 {
		t.Fatalf("expected 2 reused chunks, got %d", result.ReusedChunks)
	}

	if result.AddedChunks != 1 {
		t.Fatalf("expected 1 added chunk, got %d", result.AddedChunks)
	}

	if result.RemovedChunks != 1 {
		t.Fatalf("expected 1 removed chunk, got %d", result.RemovedChunks)
	}

	// Use tolerance for floating-point comparison.
	expectedReuseRate := 200.0 / 3.0

	if math.Abs(result.ReuseRate-expectedReuseRate) > 0.0001 {
		t.Fatalf(
			"unexpected reuse rate: got %.6f, expected %.6f",
			result.ReuseRate,
			expectedReuseRate,
		)
	}

	if result.ReusedBytes != 20 {
		t.Fatalf("expected 20 reused bytes, got %d", result.ReusedBytes)
	}

	if result.AddedBytes != 10 || result.RemovedBytes != 10 {
		t.Fatal("unexpected added or removed byte counts")
	}

	if result.Identical {
		t.Fatal("different manifests must not be identical")
	}
}

func TestCompareIdenticalManifests(t *testing.T) {
	manifest := testManifest(
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
	)

	result, err := CompareManifests(manifest, manifest)
	if err != nil {
		t.Fatal(err)
	}

	if !result.Identical {
		t.Fatal("expected identical manifests")
	}

	if result.ReusedChunks != 2 {
		t.Fatalf("expected 2 reused chunks, got %d", result.ReusedChunks)
	}

	if result.AddedChunks != 0 || result.RemovedChunks != 0 {
		t.Fatal("identical manifests should not have added or removed chunks")
	}

	if result.ReuseRate != 100 {
		t.Fatalf("expected 100%% reuse, got %f", result.ReuseRate)
	}
}

func TestCompareEmptyManifests(t *testing.T) {
	oldManifest := testManifest()
	newManifest := testManifest()

	result, err := CompareManifests(oldManifest, newManifest)
	if err != nil {
		t.Fatal(err)
	}

	if !result.Identical {
		t.Fatal("expected empty manifests to be identical")
	}

	if result.ReuseRate != 0 {
		t.Fatal("empty manifests should have a zero reuse rate")
	}
}

func TestCompareDuplicateChunks(t *testing.T) {
	oldManifest := testManifest(
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	)

	newManifest := testManifest(
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	)

	result, err := CompareManifests(oldManifest, newManifest)
	if err != nil {
		t.Fatal(err)
	}

	if result.ReusedChunks != 1 {
		t.Fatalf("expected 1 reused occurrence, got %d", result.ReusedChunks)
	}

	if result.RemovedChunks != 1 {
		t.Fatalf("expected 1 removed occurrence, got %d", result.RemovedChunks)
	}
}
