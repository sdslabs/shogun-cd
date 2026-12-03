package commands

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCommand = &cobra.Command{
	Use:          "shogun",
	Short:        "Command-Line for Shogun-CD.",
	SilenceUsage: true,
}

var server string

func Execute() error {
	return rootCommand.Execute()
}

func init() {
	rootCommand.PersistentFlags().StringVarP(&server, "server", "s", "", "Shogun server URL (env=SHOGUN_SERVER)")
}

func getServer() string {
	if server != "" {
		return server
	}

	if env := os.Getenv("SHOGUN_SERVER"); env != "" {
		return env
	}

	return "http://localhost:7007"
}
