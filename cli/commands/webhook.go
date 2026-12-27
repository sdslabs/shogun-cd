package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/kunalvirwal/shogun-cd/cli/config"
	"github.com/kunalvirwal/shogun-cd/internal/utils"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

type trigger struct {
	triggerPayload []string
}
type create struct {
	pipeline string
	alias    string
}
type list struct {
	pipeline string
}

func newWebhookCommand(f *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hook",
		Short: "Webhook Commands",
		Long:  "Trigger, Create, Delete, List, Activate and Deactivate Webhooks",
	}
	cmd.AddCommand(newWebhookTriggerCommand(f))
	cmd.AddCommand(newWebhookCreateCommand(f))
	cmd.AddCommand(newWebhookDeleteCommand(f))
	cmd.AddCommand(newWebhookDeactivateCommand(f))
	cmd.AddCommand(newWebhookActivateCommand(f))
	cmd.AddCommand(newWebhookListCommand(f))

	return cmd
}

func newWebhookTriggerCommand(f *Factory) *cobra.Command {
	t := &trigger{}
	cmd := &cobra.Command{
		Use:   "trigger <slug>",
		Short: "Trigger a webhook using slug",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := args[0]
			values, err := parseKeyValues(t.triggerPayload)
			if err != nil {
				return err
			}
			body, err := json.Marshal(values)
			if err != nil {
				return fmt.Errorf("failed to encode payload: %w", err)
			}
			secret, err := t.getSecret(slug)
			if err != nil {
				return err
			}
			c, err := f.newClient()
			if err != nil {
				return err
			}
			if err := c.TriggerWebhook(slug, body, secret); err != nil {
				return err
			}
			fmt.Println("Webhook triggered: pipeline run started")
			return nil
		},
	}
	cmd.Flags().StringArrayVarP(&t.triggerPayload, "env", "e", nil, "Payload value in KEY=VALUE format (can repeat)")

	return cmd
}

func (t *trigger) getSecret(slug string) (string, error) {
	if env := os.Getenv("SHOGUN_WEBHOOK_SECRET"); env != "" {
		return env, nil
	}
	cfg, err := config.Load()
	if err != nil {
		return "", fmt.Errorf("failed to load config file: %w", err)
	}
	for _, w := range cfg.Webhooks {
		if w.Slug == slug {
			return w.Secret, nil
		}
	}
	fmt.Print("Secret: ")
	secret, err := term.ReadPassword(int(os.Stdin.Fd()))
	if err != nil {
		return "", fmt.Errorf("failure to read webhook secret: %w", err)
	}
	fmt.Println()
	if len(secret) == 0 {
		return "", fmt.Errorf("webhook secret required: type it at the prompt or set SHOGUN_WEBHOOK_SECRET")
	}
	return string(secret), nil
}

func newWebhookCreateCommand(f *Factory) *cobra.Command {
	create := &create{}
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Used to create a webhook",
		Long:  "Create a webhook by sending in pipeline and alias using flags",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := f.newClient()
			if err != nil {
				return err
			}
			if err := utils.ValidateName(create.pipeline); err != nil {
				return err
			}
			slug, secret, err := c.CreateWebhook(create.pipeline, create.alias)
			if err != nil {
				return err
			}
			fmt.Println("Webhook created with pipeline name:", create.pipeline, "and alias:", create.alias)
			fmt.Println("Slug:", slug)
			fmt.Println("Secret:", secret)
			fmt.Fprintln(os.Stderr, "Copy this key now. It will not be shown again.")
			data, err := config.Load()
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}
			cfg := &config.Config{
				APIKey:   data.APIKey,
				Email:    data.Email,
				Server:   data.Server,
				Webhooks: append(data.Webhooks, config.HookInfo{Slug: slug, Secret: secret}),
			}
			if err := config.Save(cfg); err != nil {
				return fmt.Errorf("webhook created but not saved to config: %w", err)
			}

			return nil
		},
	}
	cmd.Flags().StringVar(&create.pipeline, "pipeline", "", "Name of the pipeline to trigger")
	cmd.Flags().StringVar(&create.alias, "alias", "", "Name of the webhook")
	cmd.MarkFlagRequired("pipeline")
	cmd.MarkFlagRequired("alias")
	return cmd
}

func newWebhookDeleteCommand(f *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <slug>",
		Short: "Delete webhook using slug",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := args[0]
			c, err := f.newClient()
			if err != nil {
				return err
			}
			if err := c.DeleteWebhook(slug); err != nil {
				return err
			}
			fmt.Println("Webhook deleted:", slug)
			return nil
		},
	}
	return cmd
}

func newWebhookDeactivateCommand(f *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "deactivate <slug>",
		Short: "Deactivate a webhook using slug",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := args[0]
			c, err := f.newClient()
			if err != nil {
				return err
			}
			if err := c.DeactivateWebhook(slug); err != nil {
				return err
			}
			data, err := config.Load()
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}
			hooks := make([]config.HookInfo, 0, len(data.Webhooks))
			for _, w := range data.Webhooks {
				if w.Slug != slug {
					hooks = append(hooks, w)
				}
			}
			cfg := &config.Config{
				APIKey:   data.APIKey,
				Email:    data.Email,
				Server:   data.Server,
				Webhooks: hooks,
			}
			if err := config.Save(cfg); err != nil {
				return fmt.Errorf("webhook created but not saved to config: %w", err)
			}

			fmt.Println("Webhook deactivated:", slug)
			return nil
		},
	}
	return cmd
}

func newWebhookActivateCommand(f *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "activate <slug>",
		Short: "Activate a webhook using slug as an argument",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := args[0]
			c, err := f.newClient()
			if err != nil {
				return err
			}
			if err := c.ActivateWebhook(slug); err != nil {
				return err
			}
			fmt.Println("Webhook activated:", slug)
			return nil
		},
	}
	return cmd
}

func newWebhookListCommand(f *Factory) *cobra.Command {
	l := &list{}
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Used to list webhooks",
		Long:  "List all webhooks or webhooks per pipeline using --pipeline flag",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := f.newClient()
			if err != nil {
				return err
			}
			if l.pipeline != "" {
				if err := utils.ValidateName(l.pipeline); err != nil {
					return err
				}
			}
			webhook, err := c.ListWebhooks(l.pipeline)
			if err != nil {
				return err
			}

			write := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
			defer write.Flush()
			fmt.Fprintln(write, "Slug\tPipeline\tAlias\tCreated By\tCreated At\tActive")
			for _, w := range webhook {
				fmt.Fprintf(write, "%s\t%s\t%s\t%s\t%s\t%t\n", w.Slug, w.Pipeline, w.Alias, w.CreatedBy, w.CreatedAt.Format("02-Jan-2006 15:04"), w.IsActive)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&l.pipeline, "pipeline", "", "Check webhooks of a particular pipeline")
	return cmd
}
