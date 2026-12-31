package main

import (
	"net/http"
	"os"
	"time"

	"github.com/kunalvirwal/shogun-cd/cli/pkg/cliutils"
	"github.com/kunalvirwal/shogun-cd/cli/pkg/root"
)

func main() {
	httpClient := &http.Client{Timeout: 10 * time.Second}
	f := cliutils.NewFactory(httpClient)
	cmd := root.NewRootCommand(f)
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
