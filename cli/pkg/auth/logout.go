package auth

import (
	"fmt"

	"github.com/kunalvirwal/shogun-cd/cli/config"
	"github.com/kunalvirwal/shogun-cd/cli/pkg/cliutils"
	"github.com/spf13/cobra"
)

func NewLogoutCommand(f *cliutils.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "logout",
		Short: "Logout of shogun server",
		Long:  "Removes saved API key and email from this device",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := f.LoadConfig()
			if err != nil {
				return fmt.Errorf("failed to load config file: %w", err)
			}
			cfg := &config.Config{
				APIKey:   "",
				Email:    "",
				Webhooks: data.Webhooks,
				Server:   data.Server,
			}
			if err := f.SaveConfig(cfg); err != nil {
				return fmt.Errorf("failed to save information in config file: %w", err)
			}
			fmt.Println("Logged out")
			return nil
		},
	}
	return cmd
}
