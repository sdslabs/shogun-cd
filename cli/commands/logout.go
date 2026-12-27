package commands

import (
	"fmt"

	"github.com/kunalvirwal/shogun-cd/cli/config"
	"github.com/spf13/cobra"
)

func newLogoutCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "logout",
		Short: "Logout of shogun server",
		Long:  "Removes saved API key and email from this device",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := config.Load()
			if err != nil {
				return fmt.Errorf("failed to load config data: %w", err)
			}
			cfg := &config.Config{
				APIKey:   "",
				Email:    "",
				Webhooks: data.Webhooks,
				Server:   data.Server,
			}
			if err := config.Save(cfg); err != nil {
				return fmt.Errorf("failed to log out: %w", err)
			}
			fmt.Println("Logged out")
			return nil
		},
	}
	return cmd
}
