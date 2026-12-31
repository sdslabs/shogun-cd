package auth

import (
	"fmt"

	"github.com/kunalvirwal/shogun-cd/cli/config"
	"github.com/kunalvirwal/shogun-cd/cli/pkg/cliutils"
	"github.com/spf13/cobra"
)

func NewDisconnectCommand(f *cliutils.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "disconnect",
		Short: "Disconnect from shogun server",
		Long:  "Removes saved server from the current device",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := f.LoadConfig()
			if err != nil {
				return fmt.Errorf("failed to load config file: %w", err)
			}
			cfg := &config.Config{
				APIKey:   data.APIKey,
				Email:    data.Email,
				Webhooks: data.Webhooks,
				Server:   "",
			}
			if err := f.SaveConfig(cfg); err != nil {
				return fmt.Errorf("failed to save information in config file: %w", err)
			}
			fmt.Println("disconnected from shogun server")
			return nil
		},
	}
	return cmd
}
