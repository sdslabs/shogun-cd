package commands

import "github.com/spf13/cobra"

func newAPIKeyCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "key",
		Short: "API Key command",
	}
	return cmd
}
