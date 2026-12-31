package auth

import (
	"fmt"
	"os"

	"github.com/kunalvirwal/shogun-cd/cli/pkg/cliutils"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

type register struct {
	email string
}

func NewRegisterCommand(f *cliutils.Factory) *cobra.Command {
	r := &register{}
	cmd := &cobra.Command{
		Use:   "register",
		Short: "Register into Shogun server",
		Long:  "Register using email and password using --email flag and entering password in the hidden prompt. Also enter server through --server flag",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Print("Password: ")
			pass, err := term.ReadPassword(int(os.Stdin.Fd()))
			if err != nil {
				return fmt.Errorf("failed to read password: %w", err)
			}
			fmt.Println()
			if len(pass) == 0 {
				return fmt.Errorf("password required")
			}
			c, err := f.NewClient()
			if err != nil {
				return err
			}
			if err := c.Register(r.email, string(pass)); err != nil {
				return fmt.Errorf("failed to register: %w", err)
			}
			fmt.Printf("registered successfully as %s\n", r.email)
			return nil
		},
	}
	cmd.Flags().StringVar(&r.email, "email", "", "Email to register into Shogun server")
	cmd.MarkFlagRequired("email")
	return cmd
}
