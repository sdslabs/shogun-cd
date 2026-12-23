package commands

import "github.com/spf13/cobra"

func newTargetCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "target",
		Short: "Target Commands",
	}
	return cmd
}
