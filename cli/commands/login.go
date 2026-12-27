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
		Long:  "Login using Email + Password or using API key. Not using email flag allows API Key login",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if l.loginEmail != "" {
				fmt.Print("Password: ")
				pass, err := term.ReadPassword(int(os.Stdin.Fd()))
				if err != nil {
					return fmt.Errorf("failure to read password: %w", err)
				}
				fmt.Println()
				c := client.NewClient(f.getServer(), f.getCredentials(), f.http)
				token, err := c.Login(l.loginEmail, string(pass))
				if err != nil {
					return fmt.Errorf("failed to login: %w", err)
				}
				c = client.NewClient(f.getServer(), token, f.http)
				alias := randomAlias()
				key, err := c.CreateAPIKey(alias, l.loginEmail)
				if err != nil {
					return fmt.Errorf("failed to create api key: %w", err)
				}
				cfg := &config.Config{
					Email:  l.loginEmail,
					APIKey: key,
					Server: f.getServer(),
				}
				if err := config.Save(cfg); err != nil {
					return fmt.Errorf("failed to save key: %w", err)
				}
				fmt.Println("Logged in as", l.loginEmail)
				fmt.Printf("API key %q created and saved\n", alias)
				return nil
			}
			fmt.Print("API Key: ")
			key, err := term.ReadPassword(int(os.Stdin.Fd()))
			if err != nil {
				return fmt.Errorf("failure to read API key: %w", err)
			}
			fmt.Println()
			c := client.NewClient(f.getServer(), f.getCredentials(), f.http)
			email, err := c.APIKeyLogin(string(key))
			if err != nil {
				return fmt.Errorf("failed to login: %w", err)
			}
			cfg := &config.Config{
				APIKey: string(key),
				Server: f.getServer(),
				Email:  email,
			}
			if err := config.Save(cfg); err != nil {
				return fmt.Errorf("failed to save key: %w", err)
			}
			fmt.Println("Logged in as", email)
			return nil

		},
	}
	cmd.Flags().StringVar(&l.loginEmail, "email", "", "Shogun email for login and authentication")
	return cmd
}
