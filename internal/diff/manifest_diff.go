package diff

import (
	"fmt"
	"sort"

	"github.com/SarthakD-8/flux/internal/store"
)

type ChunkChange struct {
	Hash  string
	Size  int
	Count int
}

type ManifestDiff struct {
	OldManifestHash string
	NewManifestHash string

	OldFileHash string
	NewFileHash string

	OldMerkleRoot string
	NewMerkleRoot string

	Identical bool

	OldChunkCount int
	NewChunkCount int

	ReusedChunks  int
	AddedChunks   int
	RemovedChunks int

	ReusedBytes  int64
	AddedBytes   int64
	RemovedBytes int64

	ReuseRate float64

	Added   []ChunkChange
	Removed []ChunkChange
}

// CompareManifests compares two validated file manifests.
func CompareManifests(
	oldManifest store.FileManifest,
	newManifest store.FileManifest,
) (*ManifestDiff, error) {
	oldTree, err := BuildMerkleTree(oldManifest)
	if err != nil {
		return nil, fmt.Errorf("build old Merkle tree: %w", err)
	}

	newTree, err := BuildMerkleTree(newManifest)
	if err != nil {
		return nil, fmt.Errorf("build new Merkle tree: %w", err)
	}

	result := &ManifestDiff{
		OldFileHash:   oldManifest.FileHash,
		NewFileHash:   newManifest.FileHash,
		OldMerkleRoot: oldTree.Root.Hash,
		NewMerkleRoot: newTree.Root.Hash,
		OldChunkCount: len(oldManifest.Chunks),
		NewChunkCount: len(newManifest.Chunks),
		Added:         make([]ChunkChange, 0),
		Removed:       make([]ChunkChange, 0),
	}

	result.Identical = result.OldMerkleRoot == result.NewMerkleRoot

	// Count old chunk occurrences. A count is needed because a file
	// may legitimately contain the same chunk more than once.
	oldCounts := make(map[string]int)
	oldSizes := make(map[string]int)

	for _, chunk := range oldManifest.Chunks {
		oldCounts[chunk.Hash]++
		oldSizes[chunk.Hash] = chunk.Size
	}

	addedCounts := make(map[string]int)
	addedSizes := make(map[string]int)

	for _, chunk := range newManifest.Chunks {
		if oldCounts[chunk.Hash] > 0 {
			oldCounts[chunk.Hash]--

			result.ReusedChunks++
			result.ReusedBytes += int64(chunk.Size)
			continue
		}

		addedCounts[chunk.Hash]++
		addedSizes[chunk.Hash] = chunk.Size

		result.AddedChunks++
		result.AddedBytes += int64(chunk.Size)
	}

	for hash, count := range oldCounts {
		if count <= 0 {
			continue
		}

		size := oldSizes[hash]

		result.Removed = append(result.Removed, ChunkChange{
			Hash:  hash,
			Size:  size,
			Count: count,
		})

		result.RemovedChunks += count
		result.RemovedBytes += int64(size) * int64(count)
	}

	for hash, count := range addedCounts {
		result.Added = append(result.Added, ChunkChange{
			Hash:  hash,
			Size:  addedSizes[hash],
			Count: count,
		})
	}

	sort.Slice(result.Added, func(i, j int) bool {
		return result.Added[i].Hash < result.Added[j].Hash
	})

	sort.Slice(result.Removed, func(i, j int) bool {
		return result.Removed[i].Hash < result.Removed[j].Hash
	})

	if result.NewChunkCount > 0 {
		result.ReuseRate = float64(result.ReusedChunks) /
			float64(result.NewChunkCount) * 100
	}

	return result, nil
}
