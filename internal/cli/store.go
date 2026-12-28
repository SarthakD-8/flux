package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	fluxdiff "github.com/SarthakD-8/flux/internal/diff"
	"github.com/SarthakD-8/flux/internal/store"
)

func storeCommand(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf(
			"usage: flux store <put|get|verify|stats|put-file|get-file|diff>",
		)
	}

	engine, err := store.Open(store.DefaultRoot())
	if err != nil {
		return err
	}
	defer engine.Close()

	ctx := context.Background()

	switch args[0] {
	case "put":
		if len(args) != 2 {
			return fmt.Errorf("usage: flux store put <file>")
		}

		content, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}

		info, reused, err := engine.Put(ctx, content)
		if err != nil {
			return err
		}

		fmt.Println("Object hash:", info.Hash)
		fmt.Println("Logical size:", info.Size)
		fmt.Println("Stored size:", info.StoredSize)
		fmt.Println("Encoding:", info.Encoding)
		fmt.Println("Reused:", reused)

	case "get":
		if len(args) != 3 {
			return fmt.Errorf(
				"usage: flux store get <hash> <output-file>",
			)
		}

		content, err := engine.Get(ctx, args[1])
		if err != nil {
			return err
		}

		output := filepath.Clean(args[2])

		if err := os.WriteFile(output, content, 0644); err != nil {
			return err
		}

		fmt.Println("Object retrieved:", output)

	case "verify":
		if len(args) != 2 {
			return fmt.Errorf("usage: flux store verify <hash>")
		}

		if err := engine.Verify(ctx, args[1]); err != nil {
			return err
		}

		fmt.Println("Object integrity verified.")

	case "stats":
		stats, err := engine.GetStats(ctx)
		if err != nil {
			return err
		}

		fmt.Println("========== FLUX STORE ==========")
		fmt.Println("Objects:", stats.ObjectCount)
		fmt.Printf("Logical size: %d bytes\n", stats.LogicalSize)
		fmt.Printf("Stored size: %d bytes\n", stats.PhysicalSize)

		if stats.LogicalSize > 0 {
			saved := stats.LogicalSize - stats.PhysicalSize
			fmt.Printf("Storage savings: %d bytes\n", saved)
		}

	case "put-file":
		if len(args) != 2 {
			return fmt.Errorf("usage: flux store put-file <file>")
		}

		content, err := os.ReadFile(args[1])
		if err != nil {
			return fmt.Errorf("read input file: %w", err)
		}

		info, err := engine.PutFile(ctx, content)
		if err != nil {
			return fmt.Errorf("store file: %w", err)
		}

		fmt.Println("========== FLUX FILE STORED ==========")
		fmt.Println("Source:", args[1])
		fmt.Println("File hash:", info.FileHash)
		fmt.Println("Manifest hash:", info.ManifestHash)
		fmt.Printf("File size: %d bytes\n", info.Size)
		fmt.Println("Chunks:", info.ChunkCount)
		fmt.Println("Reused chunks:", info.ReusedChunks)

		if info.ChunkCount > 0 {
			rate := float64(info.ReusedChunks) /
				float64(info.ChunkCount) * 100

			fmt.Printf("Chunk reuse rate: %.2f%%\n", rate)
		}

	case "get-file":
		if len(args) != 3 {
			return fmt.Errorf(
				"usage: flux store get-file <manifest-hash> <output-file>",
			)
		}

		content, err := engine.GetFile(ctx, args[1])
		if err != nil {
			return fmt.Errorf("reconstruct file: %w", err)
		}

		output := filepath.Clean(args[2])

		if err := os.WriteFile(output, content, 0644); err != nil {
			return fmt.Errorf("write reconstructed file: %w", err)
		}

		fmt.Println("========== FLUX FILE RESTORED ==========")
		fmt.Println("Manifest:", args[1])
		fmt.Println("Output:", output)
		fmt.Printf("Restored size: %d bytes\n", len(content))

	case "diff":
		if len(args) != 3 {
			return fmt.Errorf(
				"usage: flux store diff <old-manifest-hash> <new-manifest-hash>",
			)
		}

		result, err := fluxdiff.DiffFileVersions(ctx, engine, args[1], args[2])
		if err != nil {
			return fmt.Errorf("calculate file diff: %w", err)
		}

		fmt.Println("========== FLUX FILE DIFF ==========")
		fmt.Println("Old manifest:", result.OldManifestHash)
		fmt.Println("New manifest:", result.NewManifestHash)
		fmt.Println("Old file hash:", result.OldFileHash)
		fmt.Println("New file hash:", result.NewFileHash)

		fmt.Println("\n========== MERKLE ROOTS ==========")
		fmt.Println("Old Merkle root:", result.OldMerkleRoot)
		fmt.Println("New Merkle root:", result.NewMerkleRoot)
		fmt.Println("Identical:", result.Identical)

		fmt.Println("\n========== CHUNK SUMMARY ==========")
		fmt.Println("Old chunks:", result.OldChunkCount)
		fmt.Println("New chunks:", result.NewChunkCount)
		fmt.Println("Reused chunks:", result.ReusedChunks)
		fmt.Println("Added chunks:", result.AddedChunks)
		fmt.Println("Removed chunks:", result.RemovedChunks)

		fmt.Println("\n========== DATA SUMMARY ==========")
		fmt.Printf("Reused bytes: %d\n", result.ReusedBytes)
		fmt.Printf("Added bytes: %d\n", result.AddedBytes)
		fmt.Printf("Removed bytes: %d\n", result.RemovedBytes)
		fmt.Printf("Reuse rate: %.2f%%\n", result.ReuseRate)

		if len(result.Added) > 0 {
			fmt.Println("\n========== ADDED CHUNKS ==========")
			for _, chunk := range result.Added {
				fmt.Printf(
					"Hash: %s | Size: %d | Count: %d\n",
					chunk.Hash,
					chunk.Size,
					chunk.Count,
				)
			}
		}

		if len(result.Removed) > 0 {
			fmt.Println("\n========== REMOVED CHUNKS ==========")
			for _, chunk := range result.Removed {
				fmt.Printf(
					"Hash: %s | Size: %d | Count: %d\n",
					chunk.Hash,
					chunk.Size,
					chunk.Count,
				)
			}
		}

	default:
		return fmt.Errorf("unknown store command %q", args[0])
	}

	return nil
}
