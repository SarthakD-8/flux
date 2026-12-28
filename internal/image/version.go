package image

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/SarthakD-8/flux/internal/manifest"
)

// LayerChange describes a layer difference between two image versions.
type LayerChange struct {
	OldIndex  int    `json:"old_index"`
	NewIndex  int    `json:"new_index"`
	OldDigest string `json:"old_digest,omitempty"`
	NewDigest string `json:"new_digest,omitempty"`
	OldSize   int64  `json:"old_size,omitempty"`
	NewSize   int64  `json:"new_size,omitempty"`
}

// LayerUpdate describes what the destination needs to do for a target layer.
type LayerUpdate struct {
	Action      string                    `json:"action"`
	TargetIndex int                       `json:"target_index"`
	SourceIndex int                       `json:"source_index"`
	Layer       manifest.LayerDescriptor  `json:"layer"`
	Previous    *manifest.LayerDescriptor `json:"previous,omitempty"`
}

// ImageDiff summarizes differences between two image versions.
type ImageDiff struct {
	OldManifestHash string `json:"old_manifest_hash"`
	NewManifestHash string `json:"new_manifest_hash"`

	ConfigChanged bool `json:"config_changed"`

	OldLayerCount int `json:"old_layer_count"`
	NewLayerCount int `json:"new_layer_count"`

	ReusedLayers   int `json:"reused_layers"`
	AddedLayers    int `json:"added_layers"`
	RemovedLayers  int `json:"removed_layers"`
	ModifiedLayers int `json:"modified_layers"`

	ReusedBytes  int64 `json:"reused_bytes"`
	AddedBytes   int64 `json:"added_bytes"`
	RemovedBytes int64 `json:"removed_bytes"`

	ReuseRate float64 `json:"reuse_rate"`

	Reused   []LayerChange `json:"reused"`
	Added    []LayerChange `json:"added"`
	Removed  []LayerChange `json:"removed"`
	Modified []LayerChange `json:"modified"`

	UpdatePlan []LayerUpdate `json:"update_plan"`
}

// CompareImageVersions compares two stored image manifests and generates
// an ordered plan for transitioning from the old image to the new image.
func (s *Service) CompareImageVersions(
	ctx context.Context,
	oldManifestHash string,
	newManifestHash string,
) (*ImageDiff, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if oldManifestHash == "" || newManifestHash == "" {
		return nil, errors.New("both image manifest hashes are required")
	}

	oldImage, err := s.GetImage(ctx, oldManifestHash)
	if err != nil {
		return nil, fmt.Errorf("load old image: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	newImage, err := s.GetImage(ctx, newManifestHash)
	if err != nil {
		return nil, fmt.Errorf("load new image: %w", err)
	}

	result := compareImageManifests(
		oldManifestHash,
		newManifestHash,
		oldImage,
		newImage,
	)

	sort.Slice(result.UpdatePlan, func(i, j int) bool {
		return result.UpdatePlan[i].TargetIndex <
			result.UpdatePlan[j].TargetIndex
	})

	return result, nil
}

func compareImageManifests(
	oldHash string,
	newHash string,
	oldImage manifest.ImageManifest,
	newImage manifest.ImageManifest,
) *ImageDiff {
	result := &ImageDiff{
		OldManifestHash: oldHash,
		NewManifestHash: newHash,
		ConfigChanged:   oldImage.Config.Digest != newImage.Config.Digest,
		OldLayerCount:   len(oldImage.Layers),
		NewLayerCount:   len(newImage.Layers),
		Reused:          make([]LayerChange, 0),
		Added:           make([]LayerChange, 0),
		Removed:         make([]LayerChange, 0),
		Modified:        make([]LayerChange, 0),
		UpdatePlan:      make([]LayerUpdate, 0, len(newImage.Layers)),
	}

	oldLayers := oldImage.Layers
	newLayers := newImage.Layers

	// Index old layers by digest. A slice handles duplicate layer references.
	oldByDigest := make(map[string][]int)

	for i, layer := range oldLayers {
		oldByDigest[layer.Digest] = append(
			oldByDigest[layer.Digest],
			i,
		)
	}

	oldUsed := make([]bool, len(oldLayers))
	newUsed := make([]bool, len(newLayers))

	// Pass 1: find exact layer matches regardless of position.
	for newIndex, newLayer := range newLayers {
		indices := oldByDigest[newLayer.Digest]

		for _, oldIndex := range indices {
			if oldUsed[oldIndex] {
				continue
			}

			oldUsed[oldIndex] = true
			newUsed[newIndex] = true

			result.ReusedLayers++
			result.ReusedBytes += newLayer.Size

			result.Reused = append(result.Reused, LayerChange{
				OldIndex:  oldIndex,
				NewIndex:  newIndex,
				OldDigest: oldLayers[oldIndex].Digest,
				NewDigest: newLayer.Digest,
				OldSize:   oldLayers[oldIndex].Size,
				NewSize:   newLayer.Size,
			})

			result.UpdatePlan = append(
				result.UpdatePlan,
				LayerUpdate{
					Action:      "reuse",
					TargetIndex: newIndex,
					SourceIndex: oldIndex,
					Layer:       newLayer,
				},
			)

			break
		}
	}

	// Pass 2: pair unmatched layers at the same position as modifications.
	for newIndex, newLayer := range newLayers {
		if newUsed[newIndex] {
			continue
		}

		if newIndex < len(oldLayers) && !oldUsed[newIndex] {
			oldLayer := oldLayers[newIndex]
			oldUsed[newIndex] = true
			newUsed[newIndex] = true

			result.ModifiedLayers++
			result.AddedBytes += newLayer.Size
			result.RemovedBytes += oldLayer.Size

			result.Modified = append(result.Modified, LayerChange{
				OldIndex:  newIndex,
				NewIndex:  newIndex,
				OldDigest: oldLayer.Digest,
				NewDigest: newLayer.Digest,
				OldSize:   oldLayer.Size,
				NewSize:   newLayer.Size,
			})

			previous := oldLayer

			result.UpdatePlan = append(
				result.UpdatePlan,
				LayerUpdate{
					Action:      "replace",
					TargetIndex: newIndex,
					SourceIndex: newIndex,
					Layer:       newLayer,
					Previous:    &previous,
				},
			)

			continue
		}

		// No old layer is available at this position.
		newUsed[newIndex] = true

		result.AddedLayers++
		result.AddedBytes += newLayer.Size

		result.Added = append(result.Added, LayerChange{
			OldIndex:  -1,
			NewIndex:  newIndex,
			NewDigest: newLayer.Digest,
			NewSize:   newLayer.Size,
		})

		result.UpdatePlan = append(
			result.UpdatePlan,
			LayerUpdate{
				Action:      "add",
				TargetIndex: newIndex,
				SourceIndex: -1,
				Layer:       newLayer,
			},
		)
	}

	// Pass 3: anything still unused in the old image is removed.
	for oldIndex, oldLayer := range oldLayers {
		if oldUsed[oldIndex] {
			continue
		}

		result.RemovedLayers++
		result.RemovedBytes += oldLayer.Size

		result.Removed = append(result.Removed, LayerChange{
			OldIndex:  oldIndex,
			NewIndex:  -1,
			OldDigest: oldLayer.Digest,
			OldSize:   oldLayer.Size,
		})
	}

	// Reuse rate is based on the target image's total layer bytes.
	var targetBytes int64

	for _, layer := range newLayers {
		targetBytes += layer.Size
	}

	if targetBytes > 0 {
		result.ReuseRate = float64(result.ReusedBytes) /
			float64(targetBytes) * 100
	}

	return result
}
