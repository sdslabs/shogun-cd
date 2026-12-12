package main

import (
	"net/http"
	"os"
	"time"

	"github.com/kunalvirwal/shogun-cd/cli/commands"
)

func main() {
	httpClient := &http.Client{Timeout: 10 * time.Second}
	f := commands.NewFactory(httpClient)
	cmd := commands.NewRootCommand(f)
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
