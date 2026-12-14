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
		Short: "shogun login",
		Long:  "Login using Email + Password or using API key",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Print("Password: ")
			pass, err := term.ReadPassword(int(os.Stdin.Fd()))
			if err != nil {
				return fmt.Errorf("failure to read password: %w", err)
			}
			fmt.Println()
			c := client.NewClient(f.getServer(), f.http)
			token, err := c.Login(l.loginEmail, string(pass))
			if err != nil {
				return fmt.Errorf("failed to login: %w", err)
			}
			cfg := &config.Config{
				Email:  l.loginEmail,
				Token:  token,
				Server: f.getServer(),
			}
			if err := config.Save(cfg); err != nil {
				return fmt.Errorf("failed to save token: %w", err)
			}
			fmt.Println("Logged in as", l.loginEmail)
			return nil
		},
	}
	cmd.Flags().StringVar(&l.loginEmail, "email", "", "Shogun email for login and authentication")
	cmd.MarkFlagRequired("email")
	return cmd
}
