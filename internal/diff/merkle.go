package diff

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/zeebo/blake3"

	"github.com/SarthakD-8/flux/internal/store"
)

const (
	leafDomain  = "flux:merkle:leaf:v1\x00"
	nodeDomain  = "flux:merkle:node:v1\x00"
	emptyDomain = "flux:merkle:empty:v1\x00"
)

// MerkleNode represents a leaf or an internal tree node.
type MerkleNode struct {
	Hash  string
	Start int
	End   int

	Left  *MerkleNode
	Right *MerkleNode

	IsLeaf bool
}

// MerkleTree represents the complete chunk-level hash tree.
type MerkleTree struct {
	Root   *MerkleNode
	Leaves []*MerkleNode
}

// BuildMerkleTree builds a deterministic Merkle tree from a file manifest.
func BuildMerkleTree(
	manifest store.FileManifest,
) (*MerkleTree, error) {
	if err := validateManifestForTree(manifest); err != nil {
		return nil, err
	}

	tree := &MerkleTree{
		Leaves: make([]*MerkleNode, 0, len(manifest.Chunks)),
	}

	if len(manifest.Chunks) == 0 {
		tree.Root = &MerkleNode{
			Hash: hashBytes([]byte(emptyDomain)),
		}
		return tree, nil
	}

	level := make([]*MerkleNode, 0, len(manifest.Chunks))

	for i, chunk := range manifest.Chunks {
		hash, err := hashLeaf(chunk.Hash, chunk.Size)
		if err != nil {
			return nil, fmt.Errorf("hash leaf %d: %w", i, err)
		}

		leaf := &MerkleNode{
			Hash:   hash,
			Start:  i,
			End:    i + 1,
			IsLeaf: true,
		}

		tree.Leaves = append(tree.Leaves, leaf)
		level = append(level, leaf)
	}

	for len(level) > 1 {
		next := make([]*MerkleNode, 0, (len(level)+1)/2)

		for i := 0; i < len(level); i += 2 {
			left := level[i]
			right := left

			if i+1 < len(level) {
				right = level[i+1]
			}

			parent := &MerkleNode{
				Hash:  hashParent(left.Hash, right.Hash),
				Start: left.Start,
				End:   right.End,
				Left:  left,
				Right: right,
			}

			next = append(next, parent)
		}

		level = next
	}

	tree.Root = level[0]

	return tree, nil
}

func hashLeaf(chunkHash string, size int) (string, error) {
	rawHash, err := hex.DecodeString(chunkHash)
	if err != nil {
		return "", fmt.Errorf("decode chunk hash: %w", err)
	}

	if len(rawHash) != 32 {
		return "", errors.New("chunk hash must be 32 bytes")
	}

	payload := make([]byte, 0, len(leafDomain)+8+32)
	payload = append(payload, leafDomain...)

	var sizeBytes [8]byte
	binary.BigEndian.PutUint64(sizeBytes[:], uint64(size))

	payload = append(payload, sizeBytes[:]...)
	payload = append(payload, rawHash...)

	return hashBytes(payload), nil
}

func hashParent(leftHash, rightHash string) string {
	left, _ := hex.DecodeString(leftHash)
	right, _ := hex.DecodeString(rightHash)

	payload := make([]byte, 0, len(nodeDomain)+64)
	payload = append(payload, nodeDomain...)
	payload = append(payload, left...)
	payload = append(payload, right...)

	return hashBytes(payload)
}

func hashBytes(data []byte) string {
	sum := blake3.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func validateManifestForTree(
	manifest store.FileManifest,
) error {
	if manifest.Version != "flux.file-manifest.v1" {
		return errors.New("unsupported file manifest version")
	}

	if len(manifest.FileHash) != 64 {
		return errors.New("invalid file hash")
	}

	if _, err := hex.DecodeString(manifest.FileHash); err != nil {
		return errors.New("invalid file hash")
	}

	if manifest.Size < 0 {
		return errors.New("negative manifest size")
	}

	var expectedOffset int64

	for i, chunk := range manifest.Chunks {
		if chunk.Index != i {
			return fmt.Errorf("invalid chunk index at position %d", i)
		}

		if chunk.Offset != expectedOffset {
			return fmt.Errorf("invalid chunk offset at position %d", i)
		}

		if chunk.Size <= 0 {
			return fmt.Errorf("invalid chunk size at position %d", i)
		}

		if len(chunk.Hash) != 64 {
			return fmt.Errorf("invalid chunk hash at position %d", i)
		}

		if _, err := hex.DecodeString(chunk.Hash); err != nil {
			return fmt.Errorf("invalid chunk hash at position %d", i)
		}

		expectedOffset += int64(chunk.Size)
	}

	if expectedOffset != manifest.Size {
		return errors.New("chunk sizes do not match manifest size")
	}

	if manifest.Size == 0 && len(manifest.Chunks) != 0 {
		return errors.New("empty manifest cannot contain chunks")
	}

	if manifest.Size > 0 && len(manifest.Chunks) == 0 {
		return errors.New("non-empty manifest must contain chunks")
	}

	return nil
}
