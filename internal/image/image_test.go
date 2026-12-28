package image

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/SarthakD-8/flux/internal/store"
)

func newTestService(t *testing.T) *Service {
	t.Helper()

	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open store: %v", err)
	}

	t.Cleanup(func() {
		if err := st.Close(); err != nil {
			t.Errorf("close store: %v", err)
		}
	})

	service, err := NewService(st)
	if err != nil {
		t.Fatalf("create image service: %v", err)
	}

	return service
}

func testConfig() ImageConfig {
	return ImageConfig{
		Version:      ImageConfigVersion,
		Architecture: "amd64",
		OS:           "linux",
		Entrypoint:   []string{"/app/server"},
		Env:          []string{"APP_ENV=production"},
		WorkingDir:   "/app",
		User:         "1000",
	}
}

func TestCreateAndRestoreImage(t *testing.T) {
	ctx := context.Background()
	service := newTestService(t)

	layerData := bytes.Repeat([]byte("flux-container-layer-"), 12000)

	spec := ImageSpec{
		Name:   "demo-app",
		Config: testConfig(),
		Layers: []LayerInput{
			{Content: layerData},
		},
		Labels: map[string]string{
			"environment": "test",
		},
		CreatedAt: time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC),
	}

	info, err := service.CreateImage(ctx, spec)
	if err != nil {
		t.Fatalf("create image: %v", err)
	}

	if info.ManifestHash == "" {
		t.Fatal("expected manifest hash")
	}

	if info.ConfigHash == "" {
		t.Fatal("expected config hash")
	}

	if info.LayerCount != 1 {
		t.Fatalf("expected 1 layer, got %d", info.LayerCount)
	}

	imageManifest, err := service.GetImage(ctx, info.ManifestHash)
	if err != nil {
		t.Fatalf("get image: %v", err)
	}

	if imageManifest.Name != "demo-app" {
		t.Fatalf("unexpected image name: %s", imageManifest.Name)
	}

	if len(imageManifest.Layers) != 1 {
		t.Fatalf("expected 1 manifest layer, got %d", len(imageManifest.Layers))
	}

	config, err := service.GetConfig(ctx, info.ManifestHash)
	if err != nil {
		t.Fatalf("get config: %v", err)
	}

	if config.Architecture != "amd64" || config.OS != "linux" {
		t.Fatal("image configuration does not match")
	}

	restored, err := service.RestoreLayer(ctx, info.ManifestHash, 0)
	if err != nil {
		t.Fatalf("restore layer: %v", err)
	}

	if !bytes.Equal(restored, layerData) {
		t.Fatal("restored layer does not match original content")
	}
}

func TestCreateImageReusesExistingLayerChunks(t *testing.T) {
	ctx := context.Background()
	service := newTestService(t)

	layerData := bytes.Repeat([]byte("reusable-layer-content-"), 12000)

	first, err := service.CreateImage(ctx, ImageSpec{
		Name:   "demo-app",
		Config: testConfig(),
		Layers: []LayerInput{
			{Content: layerData},
		},
	})
	if err != nil {
		t.Fatalf("create first image: %v", err)
	}

	second, err := service.CreateImage(ctx, ImageSpec{
		Name:   "demo-app",
		Config: testConfig(),
		Layers: []LayerInput{
			{Content: layerData},
		},
		ParentManifest: first.ManifestHash,
	})
	if err != nil {
		t.Fatalf("create second image: %v", err)
	}

	if second.ManifestHash == first.ManifestHash {
		t.Fatal("expected a new manifest for the second image")
	}

	if second.ReusedChunks != second.ChunkCount {
		t.Fatalf(
			"expected all layer chunks to be reused: reused=%d total=%d",
			second.ReusedChunks,
			second.ChunkCount,
		)
	}
}

func TestRejectInvalidImageConfig(t *testing.T) {
	service := newTestService(t)

	_, err := service.CreateImage(context.Background(), ImageSpec{
		Name: "demo-app",
		Config: ImageConfig{
			Version: ImageConfigVersion,
			OS:      "linux",
		},
	})

	if err == nil {
		t.Fatal("expected invalid image config to be rejected")
	}
}

func TestRejectMismatchedParentName(t *testing.T) {
	ctx := context.Background()
	service := newTestService(t)

	parent, err := service.CreateImage(ctx, ImageSpec{
		Name:   "parent-app",
		Config: testConfig(),
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.CreateImage(ctx, ImageSpec{
		Name:           "different-app",
		Config:         testConfig(),
		ParentManifest: parent.ManifestHash,
	})

	if err == nil {
		t.Fatal("expected mismatched parent image name to be rejected")
	}
}

func TestRestoreLayerRejectsInvalidIndex(t *testing.T) {
	ctx := context.Background()
	service := newTestService(t)

	info, err := service.CreateImage(ctx, ImageSpec{
		Name:   "demo-app",
		Config: testConfig(),
		Layers: []LayerInput{
			{Content: []byte("layer-one")},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.RestoreLayer(ctx, info.ManifestHash, 1)
	if err == nil {
		t.Fatal("expected invalid layer index to be rejected")
	}

	_, err = service.RestoreLayer(ctx, info.ManifestHash, -1)
	if err == nil {
		t.Fatal("expected negative layer index to be rejected")
	}
}

func TestEmptyLayerCanBeRestored(t *testing.T) {
	ctx := context.Background()
	service := newTestService(t)

	info, err := service.CreateImage(ctx, ImageSpec{
		Name:   "empty-layer-app",
		Config: testConfig(),
		Layers: []LayerInput{
			{Content: []byte{}},
		},
	})
	if err != nil {
		t.Fatalf("create image with empty layer: %v", err)
	}

	restored, err := service.RestoreLayer(ctx, info.ManifestHash, 0)
	if err != nil {
		t.Fatalf("restore empty layer: %v", err)
	}

	if len(restored) != 0 {
		t.Fatalf("expected empty layer, got %d bytes", len(restored))
	}
}

func TestImageParentReference(t *testing.T) {
	ctx := context.Background()
	service := newTestService(t)

	parent, err := service.CreateImage(ctx, ImageSpec{
		Name:   "demo-app",
		Config: testConfig(),
	})
	if err != nil {
		t.Fatal(err)
	}

	child, err := service.CreateImage(ctx, ImageSpec{
		Name:           "demo-app",
		Config:         testConfig(),
		ParentManifest: parent.ManifestHash,
		Labels: map[string]string{
			"version": "2",
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	imageManifest, err := service.GetImage(ctx, child.ManifestHash)
	if err != nil {
		t.Fatal(err)
	}

	if imageManifest.ParentManifest != parent.ManifestHash {
		t.Fatal("parent manifest reference was not preserved")
	}
}

func TestRejectInvalidManifestHash(t *testing.T) {
	service := newTestService(t)

	_, err := service.GetImage(context.Background(), strings.Repeat("x", 64))
	if err == nil {
		t.Fatal("expected invalid manifest hash to be rejected")
	}

}
