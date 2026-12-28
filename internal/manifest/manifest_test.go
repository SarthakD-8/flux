package manifest

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func validTestManifest() ImageManifest {
	return ImageManifest{
		Version:   ImageManifestVersion,
		MediaType: ImageManifestMediaType,
		Name:      "demo-app",
		CreatedAt: time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC),
		Config: Descriptor{
			MediaType: ImageConfigMediaType,
			Digest:    "blake3:" + strings.Repeat("a", 64),
			Size:      256,
		},
		Layers: []LayerDescriptor{
			{
				MediaType:        ImageLayerMediaType,
				Digest:           "blake3:" + strings.Repeat("b", 64),
				FileManifestHash: strings.Repeat("c", 64),
				Size:             1024,
				ChunkCount:       2,
			},
		},
		Labels: map[string]string{
			"environment": "development",
		},
	}
}

func TestValidateImageManifest(t *testing.T) {
	if err := Validate(validTestManifest()); err != nil {
		t.Fatalf("valid manifest rejected: %v", err)
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	original := validTestManifest()

	encoded, err := Encode(original)
	if err != nil {
		t.Fatal(err)
	}

	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}

	reencoded, err := Encode(decoded)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(encoded, reencoded) {
		t.Fatal("manifest serialization is not deterministic")
	}

	if decoded.Name != original.Name {
		t.Fatalf("expected name %q, got %q", original.Name, decoded.Name)
	}

	if len(decoded.Layers) != 1 {
		t.Fatalf("expected 1 layer, got %d", len(decoded.Layers))
	}
}

func TestRejectInvalidConfigDigest(t *testing.T) {
	m := validTestManifest()
	m.Config.Digest = "sha256:" + strings.Repeat("a", 64)

	if err := Validate(m); err == nil {
		t.Fatal("expected invalid config digest to be rejected")
	}
}

func TestRejectInvalidLayerManifestHash(t *testing.T) {
	m := validTestManifest()
	m.Layers[0].FileManifestHash = "invalid"

	if err := Validate(m); err == nil {
		t.Fatal("expected invalid file manifest hash to be rejected")
	}
}

func TestRejectEmptyImageName(t *testing.T) {
	m := validTestManifest()
	m.Name = " "

	if err := Validate(m); err == nil {
		t.Fatal("expected empty image name to be rejected")
	}
}

func TestRejectInvalidLayerChunkCount(t *testing.T) {
	m := validTestManifest()
	m.Layers[0].ChunkCount = 0

	if err := Validate(m); err == nil {
		t.Fatal("expected invalid chunk count to be rejected")
	}
}

func TestRejectUnknownJSONField(t *testing.T) {
	data := []byte(`{
		"version": "flux.image-manifest.v1",
		"unexpected": true
	}`)

	if _, err := Decode(data); err == nil {
		t.Fatal("expected unknown JSON field to be rejected")
	}
}

func TestRejectTrailingJSON(t *testing.T) {
	m, err := Encode(validTestManifest())
	if err != nil {
		t.Fatal(err)
	}

	data := append(m, []byte(` {}`)...)

	if _, err := Decode(data); err == nil {
		t.Fatal("expected trailing JSON to be rejected")
	}
}
