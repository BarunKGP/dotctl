package main

import (
	"os"

	"github.com/BarunKGP/dotctl/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
