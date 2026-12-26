package commands

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/kunalvirwal/shogun-cd/cli/client"
	"github.com/spf13/cobra"
)

type createKey struct {
	owner string
}

func newAPIKeyCommand(f *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "key",
		Short: "API Key command",
		Long:  "Create, Delete and List API Keys",
	}
	cmd.AddCommand(newDeleteAPIKey(f))
	cmd.AddCommand(newAPIKeyListCommand(f))
	cmd.AddCommand(newCreateAPIKeyCommand(f))
	return cmd
}

func newCreateAPIKeyCommand(f *Factory) *cobra.Command {
	k := &createKey{}
	cmd := &cobra.Command{
		Use:   "create [alias]",
		Short: "Create API Key",
		Long:  "Create an API key. Random alias is given if not provided as an argument. Only admins can create keys for others.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			alias := randomAlias()
			if len(args) == 1 {
				alias = args[0]
			}
			owner := k.owner
			if owner == "" {
				owner = f.getEmail()
			}
			if owner == "" {
				return fmt.Errorf("no owner: log in with --email first, or pass --owner")
			}
			c := client.NewClient(f.getServer(), f.getCredentials(), f.http)
			key, err := c.CreateAPIKey(alias, owner)
			if err != nil {
				return err
			}
			fmt.Printf("API key %s created for %s\n", alias, owner)
			fmt.Println(key)
			fmt.Fprintln(os.Stderr, "Copy this key now. It will not be shown again.")
			return nil
		},
	}
	cmd.Flags().StringVar(&k.owner, "owner", "", "Email of the key's owner (admins only; defaults to you)")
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
