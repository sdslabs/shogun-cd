package root

import (
	"fmt"

	"github.com/spf13/cobra"
)

var version = "dev"

func NewVersionCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print the Shogun CLI version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("shogun", version)
		},
	}
	return cmd
}
