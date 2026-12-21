package commands

import "github.com/spf13/cobra"

func newSecretCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "secret",
		Short: "Shogun Secret Commands",
		Long:  "List, Set and Delete Shogun Secrets",
	}
	return cmd
}
