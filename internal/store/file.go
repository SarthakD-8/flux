package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/zeebo/blake3"

	"github.com/SarthakD-8/flux/internal/store/chunking"
)

const fileManifestVersion = "flux.file-manifest.v1"

// FileChunk describes one chunk belonging to a file.
type FileChunk struct {
	Index  int    `json:"index"`
	Offset int64  `json:"offset"`
	Size   int    `json:"size"`
	Hash   string `json:"hash"`
}

// FileManifest describes a complete file using immutable chunk objects.
type FileManifest struct {
	Version  string      `json:"version"`
	FileHash string      `json:"file_hash"`
	Size     int64       `json:"size"`
	Chunks   []FileChunk `json:"chunks"`
}

// FileInfo is returned after a file is stored.
type FileInfo struct {
	ManifestHash string
	FileHash     string
	Size         int64
	ChunkCount   int
	ReusedChunks int
}

// PutFile splits and stores a complete file, then stores its manifest.
func (s *Store) PutFile(
	ctx context.Context,
	content []byte,
) (FileInfo, error) {
	if err := ctx.Err(); err != nil {
		return FileInfo{}, err
	}

	digest := blake3.Sum256(content)
	fileHash := fmt.Sprintf("%x", digest)

	chunker, err := chunking.New(chunking.DefaultConfig())
	if err != nil {
		return FileInfo{}, fmt.Errorf("create chunker: %w", err)
	}

	chunks := chunker.Split(content)

	manifest := FileManifest{
		Version:  fileManifestVersion,
		FileHash: fileHash,
		Size:     int64(len(content)),
		Chunks:   make([]FileChunk, 0, len(chunks)),
	}

	reusedChunks := 0

	for _, chunk := range chunks {
		if err := ctx.Err(); err != nil {
			return FileInfo{}, err
		}

		info, reused, err := s.Put(ctx, chunk.Data)
		if err != nil {
			return FileInfo{}, fmt.Errorf(
				"store chunk %d: %w",
				chunk.Index,
				err,
			)
		}

		if info.Hash != chunk.Hash {
			return FileInfo{}, fmt.Errorf(
				"chunk %d hash mismatch: chunker=%s store=%s",
				chunk.Index,
				chunk.Hash,
				info.Hash,
			)
		}

		if reused {
			reusedChunks++
		}

		manifest.Chunks = append(manifest.Chunks, FileChunk{
			Index:  chunk.Index,
			Offset: chunk.Offset,
			Size:   chunk.Size,
			Hash:   info.Hash,
		})
	}

	manifestBytes, err := json.Marshal(manifest)
	if err != nil {
		return FileInfo{}, fmt.Errorf("encode file manifest: %w", err)
	}

	manifestInfo, _, err := s.Put(ctx, manifestBytes)
	if err != nil {
		return FileInfo{}, fmt.Errorf("store file manifest: %w", err)
	}

	return FileInfo{
		ManifestHash: manifestInfo.Hash,
		FileHash:     fileHash,
		Size:         int64(len(content)),
		ChunkCount:   len(chunks),
		ReusedChunks: reusedChunks,
	}, nil
}

// GetFile reconstructs a file from its manifest and stored chunks.

func (s *Store) GetFile(
	ctx context.Context,
	manifestHash string,
) ([]byte, error) {
	manifest, err := s.GetFileManifest(ctx, manifestHash)
	if err != nil {
		return nil, err
	}

	if manifest.Size > int64(^uint(0)>>1) {
		return nil, errors.New("file is too large for this platform")
	}

	result := make([]byte, 0, int(manifest.Size))

	for _, chunk := range manifest.Chunks {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		data, err := s.Get(ctx, chunk.Hash)
		if err != nil {
			return nil, fmt.Errorf(
				"retrieve chunk %d: %w",
				chunk.Index,
				err,
			)
		}

		if len(data) != chunk.Size {
			return nil, fmt.Errorf(
				"chunk %d size mismatch: expected %d, got %d",
				chunk.Index,
				chunk.Size,
				len(data),
			)
		}

		result = append(result, data...)
	}

	if int64(len(result)) != manifest.Size {
		return nil, errors.New("reconstructed file size mismatch")
	}

	digest := blake3.Sum256(result)
	actualHash := fmt.Sprintf("%x", digest)

	if actualHash != manifest.FileHash {
		return nil, errors.New(
			"reconstructed file integrity verification failed",
		)
	}

	return result, nil
}

func validateFileManifest(manifest FileManifest) error {
	if manifest.Version != fileManifestVersion {
		return fmt.Errorf(
			"unsupported file manifest version: %q",
			manifest.Version,
		)
	}

	if !validHash(manifest.FileHash) {
		return errors.New("invalid file hash in manifest")
	}

	if manifest.Size < 0 {
		return errors.New("negative file size in manifest")
	}

	var expectedOffset int64

	for i, chunk := range manifest.Chunks {
		if chunk.Index != i {
			return fmt.Errorf("invalid chunk index at position %d", i)
		}

		if chunk.Offset != expectedOffset {
			return fmt.Errorf("invalid offset for chunk %d", i)
		}

		if chunk.Size <= 0 {
			return fmt.Errorf("invalid size for chunk %d", i)
		}

		if !validHash(chunk.Hash) {
			return fmt.Errorf("invalid hash for chunk %d", i)
		}

		expectedOffset += int64(chunk.Size)
	}

	if expectedOffset != manifest.Size {
		return errors.New("manifest chunk sizes do not match file size")
	}

	if manifest.Size == 0 && len(manifest.Chunks) != 0 {
		return errors.New("empty file must not contain chunks")
	}

	if manifest.Size > 0 && len(manifest.Chunks) == 0 {
		return errors.New("non-empty file must contain chunks")
	}

	return nil
}

// GetFileManifest retrieves and validates a stored file manifest.
func (s *Store) GetFileManifest(
	ctx context.Context,
	manifestHash string,
) (FileManifest, error) {
	if !validHash(manifestHash) {
		return FileManifest{}, errors.New("invalid manifest hash")
	}

	data, err := s.Get(ctx, manifestHash)
	if err != nil {
		return FileManifest{}, fmt.Errorf("retrieve file manifest: %w", err)
	}

	var manifest FileManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return FileManifest{}, fmt.Errorf("decode file manifest: %w", err)
	}

	if err := validateFileManifest(manifest); err != nil {
		return FileManifest{}, fmt.Errorf("validate file manifest: %w", err)
	}

	return manifest, nil
}
