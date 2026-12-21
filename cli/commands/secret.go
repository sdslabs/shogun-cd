package commands

import (
	"fmt"

	"github.com/kunalvirwal/shogun-cd/cli/client"
	"github.com/spf13/cobra"
)

func newSecretCommand(f *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "secret",
		Short: "Shogun Secret Commands",
		Long:  "List, Set, Delete and Find Shogun Secrets",
	}
	cmd.AddCommand(newListSecretCommand(f))
	return cmd
}

func newListSecretCommand(f *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all secrets",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := client.NewClient(f.getServer(), f.getCredentials(), f.http)
			secrets, err := c.ListSecret()
			if err != nil {
				return err
			}
			if len(secrets) == 0 {
				fmt.Println("No secrets found")
				return nil
			}
			for _, s := range secrets {
				fmt.Printf("Name: %s\n", s.Name)
			}
			return nil
		},
	}
	return cmd
}
