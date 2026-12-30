package secrets

import (
	"fmt"
	"os"
	"strings"

	"github.com/kunalvirwal/shogun-cd/cli/pkg/cliutils"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

type secret struct {
	file string
}

func NewSecretCommand(f *cliutils.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "secret",
		Short: "Shogun Secret Commands",
		Long:  "List, Set, Delete Shogun Secrets",
	}
	cmd.AddCommand(newListSecretCommand(f))
	cmd.AddCommand(newSetSecretCommand(f))
	cmd.AddCommand(newDeleteSecretCommand(f))
	return cmd
}

func newListSecretCommand(f *cliutils.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List secrets",
		Long:  "List all secrets",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := f.NewClient()
			if err != nil {
				return err
			}
			secrets, err := c.ListSecret()
			if err != nil {
				return err
			}
			for _, s := range secrets {
				fmt.Printf("Name: %s\n", s.Name)
			}
			return nil
		},
	}
	return cmd
}

func newSetSecretCommand(f *cliutils.Factory) *cobra.Command {
	s := &secret{}
	cmd := &cobra.Command{
		Use:   "set [name]",
		Short: "Set Shogun Secret",
		Long:  "Shogun Secret, set secret through interactive prompt or multiple through file using --file flag",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := f.NewClient()
			if err != nil {
				return err
			}
			secrets, err := s.getSecrets(args)
			if err != nil {
				return err
			}
			if err := c.SetSecret(secrets); err != nil {
				return err
			}
			fmt.Println("Shogun secret set")
			return nil
		},
	}
	cmd.Flags().StringVar(&s.file, "file", "", "Enter the file to find secret in")
	return cmd
}

func newDeleteSecretCommand(f *cliutils.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete shogun secret",
		Long:  "Send name of secret to delete as argument",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			c, err := f.NewClient()
			if err != nil {
				return err
			}
			if err := c.DeleteSecret(name); err != nil {
				return err
			}
			fmt.Println("Secret deleted successfully")
			return nil
		},
	}
	return cmd
}

func (s *secret) getSecrets(args []string) (map[string]string, error) {
	switch {
	case len(args) == 1 && s.file != "":
		return nil, fmt.Errorf("give either a name or --file, not both")

	case s.file != "":
		data, err := os.ReadFile(s.file)
		if err != nil {
			return nil, fmt.Errorf("failed to read %s: %w", s.file, err)
		}
		var lines []string
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimRight(line, "\r")
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			lines = append(lines, line)
		}
		secrets, err := cliutils.ParseKeyValues(lines)
		if err != nil {
			return nil, err
		}
		if len(secrets) == 0 {
			return nil, fmt.Errorf("no secrets found in %s", s.file)
		}
		return secrets, nil

	case len(args) == 1:
		fmt.Print("Secret: ")
		value, err := term.ReadPassword(int(os.Stdin.Fd()))
		if err != nil {
			return nil, fmt.Errorf("failed to read secret: %w", err)
		}
		fmt.Println()
		if len(value) == 0 {
			return nil, fmt.Errorf("secret value required")
		}
		secrets := make(map[string]string)
		secrets[args[0]] = string(value)
		return secrets, nil

	default:
		return nil, fmt.Errorf("give a secret name, or --file with NAME=VALUE lines")
	}
}
