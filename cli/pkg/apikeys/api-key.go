package apikeys

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/kunalvirwal/shogun-cd/cli/pkg/cliutils"
	"github.com/spf13/cobra"
)

type apiKey struct {
	owner string
}

type listKeys struct {
	owner string
	all   bool
}

func NewAPIKeyCommand(f *cliutils.Factory) *cobra.Command {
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

func newCreateAPIKeyCommand(f *cliutils.Factory) *cobra.Command {
	k := &apiKey{}
	cmd := &cobra.Command{
		Use:   "create [alias]",
		Short: "Create API Key",
		Long:  "Create an API key. Random alias is given if not provided as an argument. Only admins can create keys for others.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			alias := cliutils.RandomAlias()
			if len(args) == 1 {
				alias = args[0]
			}
			owner := k.owner
			if owner == "" {
				owner = f.GetEmail()
			}
			if owner == "" {
				return fmt.Errorf("no owner: log in with --email first, or pass --owner")
			}
			c, err := f.NewClient()
			if err != nil {
				return err
			}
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

func newDeleteAPIKey(f *cliutils.Factory) *cobra.Command {
	k := &apiKey{}
	cmd := &cobra.Command{
		Use:   "delete <alias>",
		Short: "Delete API Key",
		Long:  "API Key, enter alias as argument to delete that API key",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			alias := args[0]
			owner := k.owner
			if owner == "" {
				owner = f.GetEmail()
			}
			if owner == "" {
				return fmt.Errorf("no owner: log in with --email first, or pass --owner")
			}
			c, err := f.NewClient()
			if err != nil {
				return err
			}
			if err := c.DeleteAPIKey(alias, owner); err != nil {
				return err
			}
			fmt.Println("API Key deleted")
			return nil
		},
	}
	cmd.Flags().StringVar(&k.owner, "owner", "", "Email of the user (for admin only)")
	return cmd
}

func newAPIKeyListCommand(f *cliutils.Factory) *cobra.Command {
	l := &listKeys{}
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List API Keys",
		Long:  "List your API keys. Admins can use --owner to list someone else's keys, or --all to list every key.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !l.all && l.owner == "" {
				l.owner = f.GetEmail()
				if l.owner == "" {
					return fmt.Errorf("no owner: log in with --email first, or pass --owner")
				}
			}
			c, err := f.NewClient()
			if err != nil {
				return err
			}
			keys, err := c.ListAPIKey(l.owner)
			if err != nil {
				return err
			}
			write := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
			defer write.Flush()
			fmt.Fprintln(write, "Alias\tOwner\tCreated By\tCreated At")
			for _, k := range keys {
				fmt.Fprintf(write, "%s\t%s\t%s\t%s\n", k.Alias, k.Owner, k.CreatedBy, k.CreatedAt.Format("02-Jan-2006 15:04"))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&l.owner, "owner", "", "List keys of this owner (admins only)")
	cmd.Flags().BoolVar(&l.all, "all", false, "List all keys (admins only)")
	cmd.MarkFlagsMutuallyExclusive("owner", "all")
	return cmd
}
