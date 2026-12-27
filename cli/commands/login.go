package commands

import (
	"fmt"
	"os"

	"github.com/kunalvirwal/shogun-cd/cli/client"
	"github.com/kunalvirwal/shogun-cd/cli/config"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

type login struct {
	loginEmail string
}

func newLoginCommand(f *Factory) *cobra.Command {
	l := &login{}
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Log in to a Shogun server",
		Long:  "Login using Email + Password",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Print("Password: ")
			pass, err := term.ReadPassword(int(os.Stdin.Fd()))
			if err != nil {
				return fmt.Errorf("failure to read password: %w", err)
			}
			fmt.Println()
			c, err := f.newClient()
			if err != nil {
				return err
			}
			token, err := c.Login(l.loginEmail, string(pass))
			if err != nil {
				return fmt.Errorf("failed to login: %w", err)
			}
			c = client.NewClient(f.getServer(), token, f.http)
			alias := randomAlias()
			data, err := config.Load()
			if err != nil {
				return fmt.Errorf("failed to load config data: %w", err)
			}
			key, err := c.CreateAPIKey(alias, l.loginEmail)
			if err != nil {
				return fmt.Errorf("failed to create api key: %w", err)
			}
			cfg := &config.Config{
				Email:    l.loginEmail,
				APIKey:   key,
				Webhooks: data.Webhooks,
				Server:   f.getServer(),
			}
			if err := config.Save(cfg); err != nil {
				return fmt.Errorf("failed to save key: %w", err)
			}
			fmt.Println("Logged in as", l.loginEmail)
			fmt.Printf("API key %q created and saved\n", alias)
			return nil

		},
	}
	cmd.Flags().StringVar(&l.loginEmail, "email", "", "Shogun email for login and authentication")
	cmd.MarkFlagRequired("email")
	return cmd
}
