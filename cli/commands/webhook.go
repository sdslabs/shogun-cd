package commands

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/kunalvirwal/shogun-cd/cli/client"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

type trigger struct {
	triggerPayload string
}
type create struct {
	pipeline string
	alias    string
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
			body, err := t.checkPayload(t.triggerPayload)
			if err != nil {
				return err
			}
			secret, err := t.getSecret()
			if err != nil {
				return err
			}
			c := client.NewClient(f.getServer(), f.getCredentials(), f.http)
			if err := c.TriggerWebhook(slug, body, secret); err != nil {
				return err
			}
			fmt.Println("Webhook triggered: pipeline run started")
			return nil
		},
	}
	cmd.Flags().StringVar(&t.triggerPayload, "payload", "{}", "Webhook payload, JSON object of string values for the pipeline")

	return cmd
}

func (t *trigger) getSecret() (string, error) {
	if env := os.Getenv("SHOGUN_WEBHOOK_SECRET"); env != "" {
		return env, nil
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

func (t *trigger) checkPayload(payload string) ([]byte, error) {
	body := []byte(payload)
	var values map[string]string
	if err := json.Unmarshal(body, &values); err != nil {
		return nil, fmt.Errorf("invalid payload, must be a JSON object with string values only: %v", err)
	}
	return body, nil
}

func newWebhookCreateCommand(f *Factory) *cobra.Command {
	create := &create{}
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Used to create a webhook",
		Long:  "Create a webhook by sending in pipeline and alias using flags",
		RunE: func(cmd *cobra.Command, args []string) error {
			c := client.NewClient(f.getServer(), f.getCredentials(), f.http)
			slug, secret, err := c.CreateWebhook(create.pipeline, create.alias)
			if err != nil {
				return err
			}
			fmt.Println("Webhook created with pipeline name:", create.pipeline, "and alias:", create.alias)
			fmt.Println("Slug:", slug)
			fmt.Println("Secret:", secret)

			return nil
		},
	}
	cmd.Flags().StringVar(&create.pipeline, "pipeline", "", "Name of the pipeline to trigger")
	cmd.Flags().StringVar(&create.alias, "alias", "", "Name of the webhook")
	return cmd
}

func newWebhookDeleteCommand(f *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <slug>",
		Short: "Delete webhook using slug",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := args[0]
			c := client.NewClient(f.getServer(), f.getCredentials(), f.http)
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
			c := client.NewClient(f.getServer(), f.getCredentials(), f.http)
			if err := c.DeactivateWebhook(slug); err != nil {
				return err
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
			c := client.NewClient(f.getServer(), f.getCredentials(), f.http)
			if err := c.ActivateWebhook(slug); err != nil {
				return err
			}
			fmt.Println("Webhook activated:", slug)
			return nil
		},
	}
	return cmd
}
