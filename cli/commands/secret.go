package commands

import (
	"fmt"
	"os"

	"github.com/kunalvirwal/shogun-cd/cli/client"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

type secret struct {
	name string
	file string
}

func newSecretCommand(f *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "secret",
		Short: "Shogun Secret Commands",
		Long:  "List, Set, Delete and Find Shogun Secrets",
	}
	cmd.AddCommand(newListSecretCommand(f))
	cmd.AddCommand(newSetSecretCommand(f))
	cmd.AddCommand(newDeleteSecretCommand(f))
	return cmd
}

func newListSecretCommand(f *Factory) *cobra.Command {
	s := &secret{}
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List secrets",
		Long:  "List all secrets or check if a secret exists using --name flag",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := client.NewClient(f.getServer(), f.getCredentials(), f.http)
			secrets, err := c.ListSecret(s.name)
			if err != nil {
				return err
			}
			if len(secrets) == 0 {
				fmt.Println("No secrets found")
				return nil
			}
			for _, s := range secrets {
				fmt.Printf("Name: %s\n", s.Name)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&s.name, "name", "", "Name to check a particular secret")
	return cmd
}

func newSetSecretCommand(f *Factory) *cobra.Command {
	s := &secret{}
	cmd := &cobra.Command{
		Use:   "set",
		Short: "Set Shogun Secret",
		Long:  "Shogun Secret, set secret using flag, env var or through interactive prompt",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := client.NewClient(f.getServer(), f.getCredentials(), f.http)
			secret, err := s.getSecret()
			if err != nil {
				return err
			}
			if err := c.SetSecret(s.name, secret); err != nil {
				return err
			}
			fmt.Println("Shogun secret set")
			return nil
		},
	}
	cmd.Flags().StringVar(&s.name, "name", "", "Set name for secret")
	cmd.MarkFlagRequired("name")
	cmd.Flags().StringVar(&s.file, "file", "", "Enter the file to find secret in")
	return cmd
}

func newDeleteSecretCommand(f *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete shogun secret",
		Long:  "Send name of secret to delete as argument",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			c := client.NewClient(f.getServer(), f.getCredentials(), f.http)
			if err := c.DeleteSecret(name); err != nil {
				return err
			}
			fmt.Println("Secret deleted successfully")
			return nil
		},
	}
	return cmd
}

func (s *secret) getSecret() (string, error) {
	if s.file != "" {
		value, err := os.ReadFile(s.file)
		if err != nil {
			return "", err
		}
		return string(value), nil
	}
	if env := os.Getenv("SHOGUN_SECRET"); env != "" {
		return env, nil
	}
	fmt.Print("Secret: ")
	secret, err := term.ReadPassword(int(os.Stdin.Fd()))
	if err != nil {
		return "", err
	}
	fmt.Println()
	if len(secret) == 0 {
		return "", fmt.Errorf("secret required: type it at the prompt, set SHOGUN_SECRET or give file address using flag")
	}
	return string(secret), nil
}
