package targets

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/kunalvirwal/shogun-cd/cli/pkg/cliutils"
	"github.com/spf13/cobra"
)

func NewTargetCommand(f *cliutils.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "target",
		Short: "Target Commands",
	}
	cmd.AddCommand(newTargetListCommand(f))
	return cmd
}
func newTargetListCommand(f *cliutils.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all targets",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := f.NewClient()
			if err != nil {
				return err
			}
			data, err := c.ListTarget()
			if err != nil {
				return err
			}
			write := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
			defer write.Flush()
			fmt.Fprintln(write, "Name\tType\tHost\tUser\tPort\tAccess Secret")
			for _, t := range data {
				fmt.Fprintf(write, "%s\t%s\t%s\t%s\t%d\t%s\n", t.Name, t.Type, t.Host, t.User, t.Port, t.AccessSecret)
			}
			return nil
		},
	}
	return cmd
}
