package manifest

import "time"

const (
	ImageManifestVersion = "flux.image-manifest.v1"

	ImageManifestMediaType = "application/vnd.flux.image-manifest.v1+json"
	ImageConfigMediaType   = "application/vnd.flux.image-config.v1+json"
	ImageLayerMediaType    = "application/vnd.flux.layer.v1"
)

// Descriptor identifies an immutable object in the FLUX content store.
type Descriptor struct {
	MediaType string `json:"media_type"`
	Digest    string `json:"digest"`
	Size      int64  `json:"size"`
}

// LayerDescriptor identifies a filesystem layer and its chunked file manifest.
type LayerDescriptor struct {
	MediaType        string `json:"media_type"`
	Digest           string `json:"digest"`
	FileManifestHash string `json:"file_manifest_hash"`
	Size             int64  `json:"size"`
	ChunkCount       int    `json:"chunk_count"`
}

// ImageManifest describes one immutable version of a container image.
type ImageManifest struct {
	Version        string            `json:"version"`
	MediaType      string            `json:"media_type"`
	Name           string            `json:"name"`
	CreatedAt      time.Time         `json:"created_at"`
	Config         Descriptor        `json:"config"`
	Layers         []LayerDescriptor `json:"layers"`
	ParentManifest string            `json:"parent_manifest,omitempty"`
	Labels         map[string]string `json:"labels,omitempty"`
}
