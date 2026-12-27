package commands

import (
	"fmt"

	"github.com/kunalvirwal/shogun-cd/cli/config"
	"github.com/spf13/cobra"
)

func newConfigCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "See config file content",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return fmt.Errorf("failed to load config file: %w", err)
			}
			if cfg.APIKey == "" {
				fmt.Println("API Key does not exist")
				fmt.Printf("Email: %s\nServer: %s\n", cfg.Email, cfg.Server)
				return nil
			}
			fmt.Printf("API Key: shogun_************\nEmail: %s\nServer: %s\n", cfg.Email, cfg.Server)
			return nil
		},
	}
	return cmd
}
