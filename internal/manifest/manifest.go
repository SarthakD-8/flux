package manifest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// Encode validates and serializes an image manifest.
func Encode(m ImageManifest) ([]byte, error) {
	if err := Validate(m); err != nil {
		return nil, fmt.Errorf("validate image manifest: %w", err)
	}

	data, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("encode image manifest: %w", err)
	}

	return data, nil
}

// Decode deserializes and validates an image manifest.
func Decode(data []byte) (ImageManifest, error) {
	var m ImageManifest

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&m); err != nil {
		return ImageManifest{}, fmt.Errorf("decode image manifest: %w", err)
	}

	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return ImageManifest{}, fmt.Errorf("unexpected trailing JSON data")
	}

	if err := Validate(m); err != nil {
		return ImageManifest{}, fmt.Errorf("validate image manifest: %w", err)
	}

	return m, nil
}
