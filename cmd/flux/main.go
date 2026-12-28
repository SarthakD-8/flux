package main

import (
	"log"
	"os"

	"github.com/SarthakD-8/flux/internal/cli"
)

func main() {
	if err := cli.Execute(os.Args[1:]); err != nil {
		log.Printf("flux: %v", err)
		os.Exit(1)
	}
}
