package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/SarthakD-8/flux/internal/store"
)

func storeCommand(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf(
			"usage: flux store <put|get|verify|stats>",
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
		fmt.Printf("Physical size: %d bytes\n", stats.PhysicalSize)

		if stats.LogicalSize > 0 {
			saved := stats.LogicalSize - stats.PhysicalSize

			fmt.Printf("Compression savings: %d bytes\n", saved)
		}

	default:
		return fmt.Errorf("unknown store command %q", args[0])
	}

	return nil
}
