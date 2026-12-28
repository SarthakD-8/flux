package image

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/zeebo/blake3"

	"github.com/SarthakD-8/flux/internal/manifest"
	"github.com/SarthakD-8/flux/internal/store"
)

const ImageConfigVersion = "flux.image-config.v1"

// ImageConfig contains the runtime configuration associated with an image.
type ImageConfig struct {
	Version      string   `json:"version"`
	Architecture string   `json:"architecture"`
	OS           string   `json:"os"`
	Entrypoint   []string `json:"entrypoint,omitempty"`
	Cmd          []string `json:"cmd,omitempty"`
	Env          []string `json:"env,omitempty"`
	WorkingDir   string   `json:"working_dir,omitempty"`
	User         string   `json:"user,omitempty"`
}

// LayerInput represents the contents of one filesystem layer.
type LayerInput struct {
	Content []byte
}

// ImageSpec contains everything needed to create an image.
type ImageSpec struct {
	Name           string
	Config         ImageConfig
	Layers         []LayerInput
	ParentManifest string
	Labels         map[string]string
	CreatedAt      time.Time
}

// ImageInfo summarizes a successfully stored image.
type ImageInfo struct {
	ManifestHash string
	ConfigHash   string
	Name         string
	LayerCount   int
	ChunkCount   int
	ReusedChunks int
	CreatedAt    time.Time
}

// Service coordinates image creation and retrieval.
type Service struct {
	store *store.Store
}

// NewService creates an image service using an existing FLUX store.
func NewService(st *store.Store) (*Service, error) {
	if st == nil {
		return nil, errors.New("store cannot be nil")
	}

	return &Service{store: st}, nil
}

// CreateImage stores configuration and filesystem layers, then stores
// an immutable image manifest referencing those objects.
func (s *Service) CreateImage(
	ctx context.Context,
	spec ImageSpec,
) (ImageInfo, error) {
	if err := ctx.Err(); err != nil {
		return ImageInfo{}, err
	}

	if strings.TrimSpace(spec.Name) == "" {
		return ImageInfo{}, errors.New("image name cannot be empty")
	}

	if err := validateConfig(spec.Config); err != nil {
		return ImageInfo{}, fmt.Errorf("validate image config: %w", err)
	}

	if spec.ParentManifest != "" {
		parent, err := s.GetImage(ctx, spec.ParentManifest)
		if err != nil {
			return ImageInfo{}, fmt.Errorf("load parent image: %w", err)
		}

		if parent.Name != spec.Name {
			return ImageInfo{}, errors.New(
				"parent image name does not match new image name",
			)
		}
	}

	createdAt := spec.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	} else {
		createdAt = createdAt.UTC()
	}

	// Store each filesystem layer as a chunked file.
	layers := make([]manifest.LayerDescriptor, 0, len(spec.Layers))
	totalChunks := 0
	reusedChunks := 0

	for i, layer := range spec.Layers {
		if err := ctx.Err(); err != nil {
			return ImageInfo{}, err
		}

		fileInfo, err := s.store.PutFile(ctx, layer.Content)
		if err != nil {
			return ImageInfo{}, fmt.Errorf(
				"store image layer %d: %w",
				i,
				err,
			)
		}

		fileManifest, err := s.store.GetFileManifest(
			ctx,
			fileInfo.ManifestHash,
		)
		if err != nil {
			return ImageInfo{}, fmt.Errorf(
				"load layer manifest %d: %w",
				i,
				err,
			)
		}

		layers = append(layers, manifest.LayerDescriptor{
			MediaType:        manifest.ImageLayerMediaType,
			Digest:           "blake3:" + fileInfo.FileHash,
			FileManifestHash: fileInfo.ManifestHash,
			Size:             fileInfo.Size,
			ChunkCount:       fileInfo.ChunkCount,
		})

		totalChunks += fileInfo.ChunkCount
		reusedChunks += fileInfo.ReusedChunks

		// Ensure the layer manifest agrees with the returned file metadata.
		if fileManifest.FileHash != fileInfo.FileHash ||
			fileManifest.Size != fileInfo.Size {
			return ImageInfo{}, fmt.Errorf(
				"layer %d metadata verification failed",
				i,
			)
		}
	}

	if err := ctx.Err(); err != nil {
		return ImageInfo{}, err
	}

	// Serialize and store image configuration.
	configData, err := json.Marshal(spec.Config)
	if err != nil {
		return ImageInfo{}, fmt.Errorf("encode image config: %w", err)
	}

	configInfo, _, err := s.store.Put(ctx, configData)
	if err != nil {
		return ImageInfo{}, fmt.Errorf("store image config: %w", err)
	}

	imageManifest := manifest.ImageManifest{
		Version:   manifest.ImageManifestVersion,
		MediaType: manifest.ImageManifestMediaType,
		Name:      spec.Name,
		CreatedAt: createdAt,
		Config: manifest.Descriptor{
			MediaType: manifest.ImageConfigMediaType,
			Digest:    "blake3:" + configInfo.Hash,
			Size:      configInfo.Size,
		},
		Layers:         layers,
		ParentManifest: spec.ParentManifest,
		Labels:         spec.Labels,
	}

	manifestData, err := manifest.Encode(imageManifest)
	if err != nil {
		return ImageInfo{}, fmt.Errorf("encode image manifest: %w", err)
	}

	manifestInfo, _, err := s.store.Put(ctx, manifestData)
	if err != nil {
		return ImageInfo{}, fmt.Errorf("store image manifest: %w", err)
	}

	return ImageInfo{
		ManifestHash: manifestInfo.Hash,
		ConfigHash:   configInfo.Hash,
		Name:         spec.Name,
		LayerCount:   len(layers),
		ChunkCount:   totalChunks,
		ReusedChunks: reusedChunks,
		CreatedAt:    createdAt,
	}, nil
}

func validateConfig(config ImageConfig) error {
	if config.Version != ImageConfigVersion {
		return fmt.Errorf("unsupported config version %q", config.Version)
	}

	if strings.TrimSpace(config.Architecture) == "" {
		return errors.New("architecture cannot be empty")
	}

	if strings.TrimSpace(config.OS) == "" {
		return errors.New("operating system cannot be empty")
	}

	return nil
}

// GetImage retrieves and validates an image manifest.
func (s *Service) GetImage(
	ctx context.Context,
	manifestHash string,
) (manifest.ImageManifest, error) {
	if err := ctx.Err(); err != nil {
		return manifest.ImageManifest{}, err
	}

	if len(manifestHash) != 64 {
		return manifest.ImageManifest{}, errors.New("invalid image manifest hash")
	}

	data, err := s.store.Get(ctx, manifestHash)
	if err != nil {
		return manifest.ImageManifest{}, fmt.Errorf(
			"retrieve image manifest: %w",
			err,
		)
	}

	result, err := manifest.Decode(data)
	if err != nil {
		return manifest.ImageManifest{}, fmt.Errorf(
			"decode image manifest: %w",
			err,
		)
	}

	return result, nil
}

// GetConfig retrieves and validates the configuration referenced by an image.
func (s *Service) GetConfig(
	ctx context.Context,
	manifestHash string,
) (ImageConfig, error) {
	imageManifest, err := s.GetImage(ctx, manifestHash)
	if err != nil {
		return ImageConfig{}, err
	}

	configHash := strings.TrimPrefix(
		imageManifest.Config.Digest,
		"blake3:",
	)

	data, err := s.store.Get(ctx, configHash)
	if err != nil {
		return ImageConfig{}, fmt.Errorf("retrieve image config: %w", err)
	}

	if int64(len(data)) != imageManifest.Config.Size {
		return ImageConfig{}, errors.New("image config size mismatch")
	}

	var config ImageConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return ImageConfig{}, fmt.Errorf("decode image config: %w", err)
	}

	if err := validateConfig(config); err != nil {
		return ImageConfig{}, fmt.Errorf("validate image config: %w", err)
	}

	return config, nil
}

// RestoreLayer reconstructs one filesystem layer from its file manifest.
func (s *Service) RestoreLayer(
	ctx context.Context,
	manifestHash string,
	layerIndex int,
) ([]byte, error) {
	imageManifest, err := s.GetImage(ctx, manifestHash)
	if err != nil {
		return nil, err
	}

	if layerIndex < 0 || layerIndex >= len(imageManifest.Layers) {
		return nil, fmt.Errorf(
			"layer index %d out of range",
			layerIndex,
		)
	}

	layer := imageManifest.Layers[layerIndex]

	content, err := s.store.GetFile(ctx, layer.FileManifestHash)
	if err != nil {
		return nil, fmt.Errorf(
			"restore layer %d: %w",
			layerIndex,
			err,
		)
	}

	digest := blake3.Sum256(content)
	actualHash := fmt.Sprintf("%x", digest)

	if "blake3:"+actualHash != layer.Digest {
		return nil, fmt.Errorf(
			"layer %d digest verification failed",
			layerIndex,
		)
	}

	if int64(len(content)) != layer.Size {
		return nil, fmt.Errorf(
			"layer %d size mismatch",
			layerIndex,
		)
	}

	return content, nil
}
