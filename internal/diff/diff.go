package diff

import (
	"context"
	"fmt"

	"github.com/SarthakD-8/flux/internal/store"
)

// DiffFileVersions retrieves and compares two stored file versions.
func DiffFileVersions(
	ctx context.Context,
	st *store.Store,
	oldManifestHash string,
	newManifestHash string,
) (*ManifestDiff, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	oldManifest, err := st.GetFileManifest(ctx, oldManifestHash)
	if err != nil {
		return nil, fmt.Errorf("load old manifest: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	newManifest, err := st.GetFileManifest(ctx, newManifestHash)
	if err != nil {
		return nil, fmt.Errorf("load new manifest: %w", err)
	}

	result, err := CompareManifests(oldManifest, newManifest)
	if err != nil {
		return nil, err
	}

	result.OldManifestHash = oldManifestHash
	result.NewManifestHash = newManifestHash

	return result, nil
}
