package commands

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/kunalvirwal/shogun-cd/cli/client"
	"github.com/spf13/cobra"
)

func newAPIKeyCommand(f *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "key",
		Short: "API Key command",
		Long:  "Delete and List API Keys",
	}
	cmd.AddCommand(newDeleteAPIKey(f))
	cmd.AddCommand(newAPIKeyListCommand(f))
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

func newAPIKeyListCommand(f *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List API Keys",
		RunE: func(cmd *cobra.Command, args []string) error {
			c := client.NewClient(f.getServer(), f.getCredentials(), f.http)
			keys, err := c.ListAPIKey()
			if err != nil {
				return err
			}
			if len(keys) == 0 {
				fmt.Println("No key found")
				return nil
			}
			write := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
			defer write.Flush()
			fmt.Fprintln(write, "Alias\tCreated By\tCreated At")
			for _, k := range keys {
				fmt.Fprintf(write, "%s\t%s\t%s\n", k.Alias, k.CreatedBy, k.CreatedAt.Format("2006-01-02 15:04"))
			}
			return nil
		},
	}
	return cmd
}
