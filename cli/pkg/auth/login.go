package auth

import (
	"fmt"
	"os"

	"github.com/kunalvirwal/shogun-cd/cli/client"
	"github.com/kunalvirwal/shogun-cd/cli/config"
	"github.com/kunalvirwal/shogun-cd/cli/pkg/cliutils"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

type login struct {
	loginEmail string
}

func NewLoginCommand(f *cliutils.Factory) *cobra.Command {
	l := &login{}
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Log in to a Shogun server",
		Long:  "Login using Email + Password. Not using email flag allows API Key login",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if l.loginEmail == "" {
				fmt.Print("API Key: ")
				key, err := term.ReadPassword(int(os.Stdin.Fd()))
				fmt.Println()
				if err != nil {
					return fmt.Errorf("failure to read key: %w", err)
				}
				if len(key) == 0 {
					return fmt.Errorf("api key required")
				}
				c, err := f.NewClient()
				if err != nil {
					return err
				}
				_, owner, err := c.Login("", "", string(key))
				if err != nil {
					return fmt.Errorf("failed to login: %w", err)
				}
				data, err := f.LoadConfig()
				if err != nil {
					return fmt.Errorf("failed to log in: %w", err)
				}
				cfg := &config.Config{
					Email:    owner,
					APIKey:   string(key),
					Webhooks: data.Webhooks,
					Server:   f.GetServer(),
				}
				if err := f.SaveConfig(cfg); err != nil {
					return fmt.Errorf("failed to log in: %w", err)
				}
				fmt.Println("Logged in as", owner)
				return nil
			}
			fmt.Print("Password: ")
			pass, err := term.ReadPassword(int(os.Stdin.Fd()))
			if err != nil {
				return fmt.Errorf("failure to read password: %w", err)
			}
			fmt.Println()
			c, err := f.NewClient()
			if err != nil {
				return err
			}
			token, _, err := c.Login(l.loginEmail, string(pass), "")
			if err != nil {
				return fmt.Errorf("failed to login: %w", err)
			}
			c = client.NewClient(f.GetServer(), token, f.Http)
			alias := cliutils.RandomAlias()
			data, err := f.LoadConfig()
			if err != nil {
				return fmt.Errorf("failed to load config file: %w", err)
			}
			key, err := c.CreateAPIKey(alias, l.loginEmail)
			if err != nil {
				return fmt.Errorf("failed to create api key: %w", err)
			}
			cfg := &config.Config{
				Email:    l.loginEmail,
				APIKey:   key,
				Webhooks: data.Webhooks,
				Server:   f.GetServer(),
			}
			if err := f.SaveConfig(cfg); err != nil {
				return fmt.Errorf("failed to save information in config file: %w", err)
			}
			fmt.Println("Logged in as", l.loginEmail)
			fmt.Printf("API key %q created and saved\n", alias)
			return nil

		},
	}
	cmd.Flags().StringVar(&l.loginEmail, "email", "", "Shogun email for login and authentication")
	return cmd
}
