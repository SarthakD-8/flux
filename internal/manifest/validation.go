package manifest

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

func Validate(m ImageManifest) error {
	if m.Version != ImageManifestVersion {
		return fmt.Errorf("unsupported image manifest version %q", m.Version)
	}

	if m.MediaType != ImageManifestMediaType {
		return fmt.Errorf("unsupported image media type %q", m.MediaType)
	}

	if strings.TrimSpace(m.Name) == "" {
		return errors.New("image name cannot be empty")
	}

	if m.CreatedAt.IsZero() {
		return errors.New("image creation time is required")
	}

	if err := validateDescriptor(m.Config); err != nil {
		return fmt.Errorf("invalid image config: %w", err)
	}

	if m.Config.MediaType != ImageConfigMediaType {
		return fmt.Errorf("unsupported config media type %q", m.Config.MediaType)
	}

	for i, layer := range m.Layers {
		if err := validateLayer(layer); err != nil {
			return fmt.Errorf("invalid layer %d: %w", i, err)
		}
	}

	if m.ParentManifest != "" && !validHexHash(m.ParentManifest) {
		return errors.New("invalid parent manifest hash")
	}

	return nil
}

func validateDescriptor(d Descriptor) error {
	if d.MediaType == "" {
		return errors.New("media type is required")
	}

	if !validBLAKE3Digest(d.Digest) {
		return errors.New("invalid BLAKE3 digest")
	}

	if d.Size <= 0 {
		return errors.New("object size must be greater than zero")
	}

	return nil
}

func validateLayer(layer LayerDescriptor) error {
	if layer.MediaType != ImageLayerMediaType {
		return fmt.Errorf("unsupported layer media type %q", layer.MediaType)
	}

	if !validBLAKE3Digest(layer.Digest) {
		return errors.New("invalid layer BLAKE3 digest")
	}

	if !validHexHash(layer.FileManifestHash) {
		return errors.New("invalid file manifest hash")
	}

	if layer.Size < 0 {
		return errors.New("layer size cannot be negative")
	}

	if layer.ChunkCount < 0 {
		return errors.New("chunk count cannot be negative")
	}

	if layer.Size == 0 && layer.ChunkCount != 0 {
		return errors.New("empty layer cannot contain chunks")
	}

	if layer.Size > 0 && layer.ChunkCount == 0 {
		return errors.New("non-empty layer must contain chunks")
	}

	return nil
}

func validBLAKE3Digest(digest string) bool {
	const prefix = "blake3:"

	if !strings.HasPrefix(digest, prefix) {
		return false
	}

	return validHexHash(strings.TrimPrefix(digest, prefix))
}

func validHexHash(hash string) bool {
	if len(hash) != 64 {
		return false
	}

	decoded, err := hex.DecodeString(hash)
	if err != nil {
		return false
	}

	return len(decoded) == 32 && strings.ToLower(hash) == hash
}
