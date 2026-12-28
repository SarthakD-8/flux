package image

import (
	"context"
	"testing"
)

func TestCompareImageVersions(t *testing.T) {
	ctx := context.Background()
	service := newTestService(t)

	oldImage, err := service.CreateImage(ctx, ImageSpec{
		Name:   "demo-app",
		Config: testConfig(),
		Layers: []LayerInput{
			{Content: []byte("base-layer")},
			{Content: []byte("dependency-layer")},
			{Content: []byte("old-application-layer")},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	newImage, err := service.CreateImage(ctx, ImageSpec{
		Name:   "demo-app",
		Config: testConfig(),
		Layers: []LayerInput{
			{Content: []byte("base-layer")},
			{Content: []byte("dependency-layer")},
			{Content: []byte("new-application-layer")},
		},
		ParentManifest: oldImage.ManifestHash,
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := service.CompareImageVersions(
		ctx,
		oldImage.ManifestHash,
		newImage.ManifestHash,
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.ReusedLayers != 2 {
		t.Fatalf("expected 2 reused layers, got %d", result.ReusedLayers)
	}

	if result.ModifiedLayers != 1 {
		t.Fatalf("expected 1 modified layer, got %d", result.ModifiedLayers)
	}

	if result.AddedLayers != 0 || result.RemovedLayers != 0 {
		t.Fatal("unexpected added or removed layers")
	}

	if result.ConfigChanged {
		t.Fatal("configuration should be unchanged")
	}

	if len(result.UpdatePlan) != 3 {
		t.Fatalf("expected 3 update operations, got %d", len(result.UpdatePlan))
	}

	for i, operation := range result.UpdatePlan {
		if operation.TargetIndex != i {
			t.Fatalf(
				"update plan is not ordered: position=%d target=%d",
				i,
				operation.TargetIndex,
			)
		}
	}
}

func TestCompareImageVersionsWithAddedAndRemovedLayers(t *testing.T) {
	ctx := context.Background()
	service := newTestService(t)

	oldImage, err := service.CreateImage(ctx, ImageSpec{
		Name:   "demo-app",
		Config: testConfig(),
		Layers: []LayerInput{
			{Content: []byte("base-layer")},
			{Content: []byte("old-dependency-layer")},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	newImage, err := service.CreateImage(ctx, ImageSpec{
		Name:   "demo-app",
		Config: testConfig(),
		Layers: []LayerInput{
			{Content: []byte("base-layer")},
			{Content: []byte("new-dependency-layer")},
			{Content: []byte("application-layer")},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := service.CompareImageVersions(
		ctx,
		oldImage.ManifestHash,
		newImage.ManifestHash,
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.ReusedLayers != 1 {
		t.Fatalf("expected 1 reused layer, got %d", result.ReusedLayers)
	}

	if result.ModifiedLayers != 1 {
		t.Fatalf("expected 1 modified layer, got %d", result.ModifiedLayers)
	}

	if result.AddedLayers != 1 {
		t.Fatalf("expected 1 added layer, got %d", result.AddedLayers)
	}

	if result.RemovedLayers != 0 {
		t.Fatalf("expected 0 removed layers, got %d", result.RemovedLayers)
	}
}

func TestCompareImageVersionsWithRemovedLayer(t *testing.T) {
	ctx := context.Background()
	service := newTestService(t)

	oldImage, err := service.CreateImage(ctx, ImageSpec{
		Name:   "demo-app",
		Config: testConfig(),
		Layers: []LayerInput{
			{Content: []byte("base-layer")},
			{Content: []byte("dependency-layer")},
			{Content: []byte("application-layer")},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	newImage, err := service.CreateImage(ctx, ImageSpec{
		Name:   "demo-app",
		Config: testConfig(),
		Layers: []LayerInput{
			{Content: []byte("base-layer")},
			{Content: []byte("dependency-layer")},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := service.CompareImageVersions(
		ctx,
		oldImage.ManifestHash,
		newImage.ManifestHash,
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.ReusedLayers != 2 {
		t.Fatalf("expected 2 reused layers, got %d", result.ReusedLayers)
	}

	if result.RemovedLayers != 1 {
		t.Fatalf("expected 1 removed layer, got %d", result.RemovedLayers)
	}
}

func TestCompareImageVersionsWithReorderedLayers(t *testing.T) {
	ctx := context.Background()
	service := newTestService(t)

	oldImage, err := service.CreateImage(ctx, ImageSpec{
		Name:   "demo-app",
		Config: testConfig(),
		Layers: []LayerInput{
			{Content: []byte("layer-a")},
			{Content: []byte("layer-b")},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	newImage, err := service.CreateImage(ctx, ImageSpec{
		Name:   "demo-app",
		Config: testConfig(),
		Layers: []LayerInput{
			{Content: []byte("layer-b")},
			{Content: []byte("layer-a")},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := service.CompareImageVersions(
		ctx,
		oldImage.ManifestHash,
		newImage.ManifestHash,
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.ReusedLayers != 2 {
		t.Fatalf("expected 2 reused layers, got %d", result.ReusedLayers)
	}

	if result.ModifiedLayers != 0 {
		t.Fatalf("expected 0 modified layers, got %d", result.ModifiedLayers)
	}

	if result.AddedLayers != 0 || result.RemovedLayers != 0 {
		t.Fatal("reordered layers should not be added or removed")
	}

	if result.UpdatePlan[0].SourceIndex != 1 ||
		result.UpdatePlan[1].SourceIndex != 0 {
		t.Fatal("reordered layer source indexes are incorrect")
	}
}

func TestCompareImageVersionsDetectsConfigChange(t *testing.T) {
	ctx := context.Background()
	service := newTestService(t)

	oldImage, err := service.CreateImage(ctx, ImageSpec{
		Name:   "demo-app",
		Config: testConfig(),
	})
	if err != nil {
		t.Fatal(err)
	}

	updatedConfig := testConfig()
	updatedConfig.Entrypoint = []string{"/app/new-server"}

	newImage, err := service.CreateImage(ctx, ImageSpec{
		Name:   "demo-app",
		Config: updatedConfig,
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := service.CompareImageVersions(
		ctx,
		oldImage.ManifestHash,
		newImage.ManifestHash,
	)
	if err != nil {
		t.Fatal(err)
	}

	if !result.ConfigChanged {
		t.Fatal("expected configuration change to be detected")
	}
}

func TestCompareIdenticalImageVersions(t *testing.T) {
	ctx := context.Background()
	service := newTestService(t)

	created, err := service.CreateImage(ctx, ImageSpec{
		Name:   "demo-app",
		Config: testConfig(),
		Layers: []LayerInput{
			{Content: []byte("base-layer")},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := service.CompareImageVersions(
		ctx,
		created.ManifestHash,
		created.ManifestHash,
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.ReusedLayers != 1 {
		t.Fatalf("expected 1 reused layer, got %d", result.ReusedLayers)
	}

	if result.ReuseRate != 100 {
		t.Fatalf("expected 100%% reuse, got %.2f", result.ReuseRate)
	}

	if result.ConfigChanged {
		t.Fatal("identical image configuration should not be marked changed")
	}
}
