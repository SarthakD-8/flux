package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/klauspost/compress/zstd"
	"github.com/zeebo/blake3"

	_ "modernc.org/sqlite"
)

type ObjectInfo struct {
	Hash       string    `json:"hash"`
	Size       int64     `json:"size"`
	StoredSize int64     `json:"stored_size"`
	Encoding   string    `json:"encoding"`
	CreatedAt  time.Time `json:"created_at"`
}

type Stats struct {
	ObjectCount  int64 `json:"object_count"`
	LogicalSize  int64 `json:"logical_size"`
	PhysicalSize int64 `json:"physical_size"`
}

type Store struct {
	root string
	db   *sql.DB

	mu sync.Mutex
}

func DefaultRoot() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", ".flux")
	}

	return filepath.Join(home, ".flux")
}

func Open(root string) (*Store, error) {
	if root == "" {
		return nil, errors.New("storage root cannot be empty")
	}

	objectsDir := filepath.Join(root, "objects")

	if err := os.MkdirAll(objectsDir, 0755); err != nil {
		return nil, fmt.Errorf("create object directory: %w", err)
	}

	dbPath := filepath.Join(root, "metadata.db")

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open metadata database: %w", err)
	}

	db.SetMaxOpenConns(1)

	s := &Store{
		root: root,
		db:   db,
	}

	if err := s.initialize(); err != nil {
		db.Close()
		return nil, err
	}

	return s, nil
}

func (s *Store) initialize() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS objects (
			hash TEXT PRIMARY KEY,
			size INTEGER NOT NULL,
			stored_size INTEGER NOT NULL,
			encoding TEXT NOT NULL DEFAULT 'zstd',
			created_at TEXT NOT NULL
		)
	`)

	if err != nil {
		return fmt.Errorf("initialize metadata: %w", err)
	}

	// Migrate databases created by the previous version.
	_, err = s.db.Exec(`
		ALTER TABLE objects
		ADD COLUMN encoding TEXT NOT NULL DEFAULT 'zstd'
	`)

	if err != nil && !strings.Contains(
		strings.ToLower(err.Error()),
		"duplicate column",
	) {
		return fmt.Errorf("migrate object metadata: %w", err)
	}

	return nil
}

func (s *Store) objectPath(hash string) string {
	return filepath.Join(
		s.root,
		"objects",
		hash[:2],
		hash,
	)
}

func (s *Store) Put(
	ctx context.Context,
	content []byte,
) (ObjectInfo, bool, error) {

	if err := ctx.Err(); err != nil {
		return ObjectInfo{}, false, err
	}

	digest := blake3.Sum256(content)
	hash := fmt.Sprintf("%x", digest)

	path := s.objectPath(hash)

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return ObjectInfo{}, false, err
	}

	// Check whether this object already exists.
	existing, err := s.getInfo(ctx, hash)

	if err == nil {
		// Verify existing content before trusting it.
		if _, verifyErr := s.getLocked(ctx, hash); verifyErr != nil {
			return ObjectInfo{}, false,
				fmt.Errorf("existing object is corrupt: %w", verifyErr)
		}

		return existing, true, nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return ObjectInfo{}, false, err
	}

	// Compress content using Zstandard.
	encoder, err := zstd.NewWriter(nil)

	if err != nil {
		return ObjectInfo{}, false, err
	}

	compressed := encoder.EncodeAll(content, nil)
	encoder.Close()

	encoding := "zstd"
	payload := compressed

	// Never store compressed data when it increases object size.
	if len(compressed) >= len(content) {
		encoding = "raw"
		payload = content
	}

	if err := ctx.Err(); err != nil {
		return ObjectInfo{}, false, err
	}

	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return ObjectInfo{}, false, err
	}

	// Write to a temporary file before publishing.
	temp, err := os.CreateTemp(dir, ".flux-tmp-*")

	if err != nil {
		return ObjectInfo{}, false, err
	}

	tempName := temp.Name()
	published := false

	defer func() {
		if !published {
			os.Remove(tempName)
		}
	}()

	if _, err := temp.Write(payload); err != nil {
		temp.Close()
		return ObjectInfo{}, false, err
	}

	if err := temp.Sync(); err != nil {
		temp.Close()
		return ObjectInfo{}, false, err
	}

	if err := temp.Close(); err != nil {
		return ObjectInfo{}, false, err
	}

	if err := ctx.Err(); err != nil {
		return ObjectInfo{}, false, err
	}

	if err := os.Rename(tempName, path); err != nil {
		return ObjectInfo{}, false,
			fmt.Errorf("publish object: %w", err)
	}

	published = true

	now := time.Now().UTC()

	info := ObjectInfo{
		Hash:       hash,
		Size:       int64(len(content)),
		StoredSize: int64(len(payload)),
		Encoding:   encoding,
		CreatedAt:  now,
	}

	// Publish metadata after successfully publishing content.
	_, err = s.db.ExecContext(
		ctx,
		`INSERT INTO objects
			(hash, size, stored_size, encoding, created_at)
		 VALUES (?, ?, ?, ?, ?)`,
		info.Hash,
		info.Size,
		info.StoredSize,
		info.Encoding,
		info.CreatedAt.Format(time.RFC3339Nano),
	)

	if err != nil {
		// The object remains on disk as an unindexed object.
		return ObjectInfo{}, false,
			fmt.Errorf("save object metadata: %w", err)
	}

	return info, false, nil
}

func (s *Store) Get(
	ctx context.Context,
	hash string,
) ([]byte, error) {

	if !validHash(hash) {
		return nil, errors.New("invalid object hash")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	return s.getLocked(ctx, hash)
}

func (s *Store) getLocked(
	ctx context.Context,
	hash string,
) ([]byte, error) {

	info, err := s.getInfo(ctx, hash)

	if err != nil {
		return nil, err
	}

	path := s.objectPath(hash)

	compressed, err := os.ReadFile(path)

	if err != nil {
		return nil, fmt.Errorf("read object: %w", err)
	}

	var content []byte

	switch info.Encoding {
	case "raw":
		content = compressed

	case "zstd":
		decoder, err := zstd.NewReader(nil)

		if err != nil {
			return nil, err
		}

		content, err = decoder.DecodeAll(compressed, nil)
		decoder.Close()

		if err != nil {
			return nil, fmt.Errorf("decompress object: %w", err)
		}

	default:
		return nil, fmt.Errorf(
			"unsupported object encoding: %s",
			info.Encoding,
		)
	}

	// Verify original content size.
	if int64(len(content)) != info.Size {
		return nil, errors.New("object size verification failed")
	}

	// Verify BLAKE3 integrity.
	digest := blake3.Sum256(content)
	actualHash := fmt.Sprintf("%x", digest)

	if actualHash != hash {
		return nil, errors.New("object integrity verification failed")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return content, nil
}

func (s *Store) getInfo(
	ctx context.Context,
	hash string,
) (ObjectInfo, error) {

	var info ObjectInfo
	var created string

	err := s.db.QueryRowContext(
		ctx,
		`SELECT hash, size, stored_size, encoding, created_at
		 FROM objects WHERE hash = ?`,
		hash,
	).Scan(
		&info.Hash,
		&info.Size,
		&info.StoredSize,
		&info.Encoding,
		&created,
	)

	if err != nil {
		return ObjectInfo{}, err
	}

	info.CreatedAt, err = time.Parse(time.RFC3339Nano, created)

	return info, err
}

func (s *Store) Verify(
	ctx context.Context,
	hash string,
) error {

	_, err := s.Get(ctx, hash)
	return err
}

func (s *Store) GetStats(ctx context.Context) (Stats, error) {
	var stats Stats

	err := s.db.QueryRowContext(
		ctx,
		`SELECT
			COUNT(*),
			COALESCE(SUM(size), 0),
			COALESCE(SUM(stored_size), 0)
		 FROM objects`,
	).Scan(
		&stats.ObjectCount,
		&stats.LogicalSize,
		&stats.PhysicalSize,
	)

	return stats, err
}

func (s *Store) Close() error {
	return s.db.Close()
}

func validHash(hash string) bool {
	if len(hash) != 64 {
		return false
	}

	for _, char := range hash {
		if !((char >= '0' && char <= '9') ||
			(char >= 'a' && char <= 'f')) {
			return false
		}
	}

	return true
}
