package root

import (
	"github.com/kunalvirwal/shogun-cd/cli/pkg/apikeys"
	"github.com/kunalvirwal/shogun-cd/cli/pkg/auth"
	"github.com/kunalvirwal/shogun-cd/cli/pkg/cliutils"
	"github.com/kunalvirwal/shogun-cd/cli/pkg/config"
	"github.com/kunalvirwal/shogun-cd/cli/pkg/pipelines"
	"github.com/kunalvirwal/shogun-cd/cli/pkg/secrets"
	"github.com/kunalvirwal/shogun-cd/cli/pkg/targets"
	"github.com/kunalvirwal/shogun-cd/cli/pkg/webhooks"
	"github.com/spf13/cobra"
)

func NewRootCommand(f *cliutils.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:          "shogun",
		Short:        "Command-Line for Shogun-CD.",
		SilenceUsage: true,
	}

	cmd.PersistentFlags().StringVarP(&f.Server, "server", "s", "", "Shogun server URL (flag>env=SHOGUN_SERVER>config file)")
	cmd.AddCommand(NewVersionCommand())
	cmd.AddCommand(webhooks.NewWebhookCommand(f))
	cmd.AddCommand(auth.NewLoginCommand(f))
	cmd.AddCommand(auth.NewLogoutCommand(f))
	cmd.AddCommand(pipelines.NewPipelineCommand(f))
	cmd.AddCommand(apikeys.NewAPIKeyCommand(f))
	cmd.AddCommand(secrets.NewSecretCommand(f))
	cmd.AddCommand(targets.NewTargetCommand(f))
	cmd.AddCommand(config.NewConfigCommand(f))
	cmd.AddCommand(auth.NewDisconnectCommand(f))
	cmd.AddCommand(auth.NewRegisterCommand(f))
	return cmd
}
