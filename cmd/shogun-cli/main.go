package main

import (
	"os"

	"github.com/kunalvirwal/shogun-cd/cli/commands"
)

func main() {
	if err := commands.Execute(); err != nil {
		os.Exit(1)
	}
}
