package commands

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/kunalvirwal/shogun-cd/cli/client"
	"github.com/kunalvirwal/shogun-cd/cli/config"
	"github.com/spf13/cobra"
)

type Factory struct {
	server string
	http   *http.Client
}

func NewFactory(httpClient *http.Client) *Factory {
	return &Factory{
		http: httpClient,
	}
}

func NewRootCommand(f *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:          "shogun",
		Short:        "Command-Line for Shogun-CD.",
		SilenceUsage: true,
	}

	cmd.PersistentFlags().StringVarP(&f.server, "server", "s", "", "Shogun server URL (flag>env=SHOGUN_SERVER>config file)")
	cmd.AddCommand(newVersionCommand())
	cmd.AddCommand(newWebhookCommand(f))
	cmd.AddCommand(newLoginCommand(f))
	cmd.AddCommand(newLogoutCommand())
	cmd.AddCommand(newPipelineCommand(f))
	cmd.AddCommand(newAPIKeyCommand(f))
	cmd.AddCommand(newSecretCommand(f))
	cmd.AddCommand(newTargetCommand(f))
	cmd.AddCommand(newConfigCommand())
	cmd.AddCommand(newDisconnectCommand())
	cmd.AddCommand(newRegisterCommand(f))
	return cmd
}

func (f *Factory) getServer() string {
	if f.server != "" {
		return f.server
	}

	if env := os.Getenv("SHOGUN_SERVER"); env != "" {
		return env
	}

	if cfg, err := config.Load(); err == nil && cfg.Server != "" {
		return cfg.Server
	}

	return ""
}

func (f *Factory) getCredentials() string {
	if env := os.Getenv("SHOGUN_API_KEY"); env != "" {
		return env
	}

	if cfg, err := config.Load(); err == nil {
		if cfg.APIKey != "" {
			return cfg.APIKey
		}
	}
	return ""
}

func (f *Factory) getEmail() string {
	if cfg, err := config.Load(); err == nil {
		return cfg.Email
	}
	return ""
}

func (f *Factory) newClient() (*client.Client, error) {
	server := f.getServer()
	if server == "" {
		return nil, fmt.Errorf("no server set: use --server or SHOGUN_SERVER")
	}
	if strings.HasPrefix(server, "http://") {
		fmt.Fprintln(os.Stderr, "Warning! Connecting over http, your API key is sent unencrypted. Using https:// is advised")
		fmt.Println()
	}
	return client.NewClient(server, f.getCredentials(), f.http), nil
}
