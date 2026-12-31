package config

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/kunalvirwal/shogun-cd/cli/pkg/cliutils"
	"github.com/spf13/cobra"
)

func NewConfigCommand(f *cliutils.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "See config file content",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := f.LoadConfig()
			if err != nil {
				return fmt.Errorf("failed to load config file: %w", err)
			}
			if cfg.APIKey == "" {
				fmt.Println("API Key does not exist")
			} else {
				fmt.Println("API Key: shogun_************")
			}
			fmt.Printf("Email: %s\nServer: %s\n", cfg.Email, cfg.Server)
			fmt.Printf("Webhooks\n")
			write := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
			defer write.Flush()
			fmt.Fprintln(write, "Slug\tSecret")
			for _, w := range cfg.Webhooks {
				fmt.Fprintf(write, "%s\t********\n", w.Slug)
			}
			return nil
		},
	}
	return cmd
}
