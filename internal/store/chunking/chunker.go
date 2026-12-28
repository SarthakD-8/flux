package chunking

import (
	"errors"
	"fmt"

	"github.com/zeebo/blake3"
)

type Config struct {
	MinSize int
	AvgSize int
	MaxSize int
}

type Chunk struct {
	Index  int
	Offset int64
	Size   int
	Hash   string
	Data   []byte
}

type Chunker struct {
	config Config
	gear   [256]uint64
}

func DefaultConfig() Config {
	return Config{
		MinSize: 16 * 1024,
		AvgSize: 64 * 1024,
		MaxSize: 256 * 1024,
	}
}

func New(config Config) (*Chunker, error) {
	if config.MinSize <= 0 {
		return nil, errors.New("minimum chunk size must be positive")
	}

	if config.AvgSize < config.MinSize {
		return nil, errors.New("average chunk size must be >= minimum")
	}

	if config.MaxSize < config.AvgSize {
		return nil, errors.New("maximum chunk size must be >= average")
	}

	c := &Chunker{
		config: config,
	}

	// Deterministic gear table.
	// Every Flux installation generates identical values.
	for i := range c.gear {
		c.gear[i] = splitMix64(uint64(i) + 0x9e3779b97f4a7c15)
	}

	return c, nil
}

func splitMix64(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

func (c *Chunker) Split(data []byte) []Chunk {
	if len(data) == 0 {
		return nil
	}

	var chunks []Chunk

	start := 0
	rolling := uint64(0)

	// Use an approximate average-size boundary mask.
	mask := uint64(1)

	for mask < uint64(c.config.AvgSize)-1 {
		mask = (mask << 1) | 1
	}

	for i := range len(data) {
		rolling = (rolling << 1) + c.gear[data[i]]

		size := i - start + 1

		if size < c.config.MinSize {
			continue
		}

		boundary := size >= c.config.MaxSize ||
			(rolling&mask) == 0

		if !boundary {
			continue
		}

		chunks = append(
			chunks,
			c.makeChunk(len(chunks), start, data[start:i+1]),
		)

		start = i + 1
		rolling = 0
	}

	// Preserve the remaining bytes.
	if start < len(data) {
		chunks = append(
			chunks,
			c.makeChunk(len(chunks), start, data[start:]),
		)
	}

	return chunks
}

func (c *Chunker) makeChunk(
	index int,
	offset int,
	data []byte,
) Chunk {
	hash := blake3.Sum256(data)

	return Chunk{
		Index:  index,
		Offset: int64(offset),
		Size:   len(data),
		Hash:   fmt.Sprintf("%x", hash),
		Data:   append([]byte(nil), data...),
	}
}
