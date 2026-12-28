package cli

import (
	"fmt"
	"net/http"
	"runtime"
	"time"

	"github.com/SarthakD-8/flux/internal/system"
)

const (
	version = "0.1.0-dev"
	daemonURL = "http://127.0.0.1:7331"
)

func Execute(args []string) error {
	if len(args) == 0 {
		printHelp()
		return nil
	}

	switch args[0] {
	case "version":
		fmt.Printf("Flux version %s\n", version)
		fmt.Printf("Go runtime: %s\n", runtime.Version())

	case "help", "--help", "-h":
		printHelp()

	case "system":
		if len(args) > 1 && args[1] == "info" {
			system.PrintInfo()
			return nil
		}
		return fmt.Errorf("usage: flux system info")

	case "ping":
		return pingDaemon()

	default:
		return fmt.Errorf("unknown command %q; run 'flux help'", args[0])
	}

	return nil
}

func printHelp() {
	fmt.Println(`
Flux - Incremental Container Engine

Usage:
  flux <command>

Commands:
  version       Show version
  system info   Show system information
  ping          Check daemon connectivity
  help          Show available commands
`)
}

func pingDaemon() error {
	client := &http.Client{
		Timeout: 3 * time.Second,
	}

	resp, err := client.Get(daemonURL + "/healthz")
	if err != nil {
		return fmt.Errorf("daemon unavailable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("daemon returned status %s", resp.Status)
	}

	fmt.Println("Flux daemon is healthy.")
	return nil
}

// Keep strings imported out of the initial implementation.
var _ = strings.TrimSpace
var _ = os.Stdout
