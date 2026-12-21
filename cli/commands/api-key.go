package commands

import (
	"fmt"

	"github.com/kunalvirwal/shogun-cd/cli/client"
	"github.com/spf13/cobra"
)

func newAPIKeyCommand(f *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "key",
		Short: "API Key command",
	}
	cmd.AddCommand(newDeleteAPIKey(f))
	return cmd
}

func newDeleteAPIKey(f *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete API Key",
		Long:  "API Key, enter alias as argument to delete that API key",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			alias := args[0]
			c := client.NewClient(f.getServer(), f.getCredentials(), f.http)
			if alias == "" {
				return fmt.Errorf("Alias to be provided as argument")
			}
			if err := c.DeleteAPIKey(alias); err != nil {
				return err
			}
			fmt.Println("API Key deleted")
			return nil
		},
	}
	return cmd
}
