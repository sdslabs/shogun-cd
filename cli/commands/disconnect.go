package commands

import (
	"fmt"

	"github.com/kunalvirwal/shogun-cd/cli/config"
	"github.com/spf13/cobra"
)

func newDisconnectCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "disconnect",
		Short: "Disconnect from shogun server",
		Long:  "Removes saved server from the current device",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := config.Load()
			if err != nil {
				return fmt.Errorf("failed to load config data: %w", err)
			}
			cfg := &config.Config{
				APIKey:   data.APIKey,
				Email:    data.Email,
				Webhooks: data.Webhooks,
				Server:   "",
			}
			if err := config.Save(cfg); err != nil {
				return fmt.Errorf("failed to disconnect: %w", err)
			}
			fmt.Println("disconnected from shogun server")
			return nil
		},
	}
	return cmd
}
