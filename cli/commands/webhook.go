package commands

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/kunalvirwal/shogun-cd/cli/client"
	"github.com/spf13/cobra"
)

type trigger struct {
	triggerSecret  string
	triggerPayload string
}

func newWebhookCommand(f *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hook",
		Short: "Webhook Commands",
		Long:  "Trigger, Create, Delete, List, Activate and Deactivate Webhooks",
	}
	cmd.AddCommand(newWebhookTriggerCommand(f))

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
			secret, err := t.getSecret()
			if err != nil {
				return err
			}
			body, err := t.checkPayload(t.triggerPayload)
			if err != nil {
				return err
			}
			c := client.NewClient(f.getServer(), f.http)
			if err := c.TriggerWebhook(slug, body, secret); err != nil {
				return err
			}
			fmt.Println("Webhook triggered: pipeline run started")
			return nil
		},
	}
	cmd.Flags().StringVar(&t.triggerSecret, "secret", "", "Webhook secret (env=SHOGUN_WEBHOOK_SECRET)")
	cmd.Flags().StringVar(&t.triggerPayload, "payload", "{}", "Webhook payload, JSON object of string values for the pipeline")

	return cmd
}

func (t *trigger) getSecret() (string, error) {
	if t.triggerSecret != "" {
		return t.triggerSecret, nil
	}
	if env := os.Getenv("SHOGUN_WEBHOOK_SECRET"); env != "" {
		return env, nil
	}
	return "", fmt.Errorf("webhook secret required: use --secret or set SHOGUN_WEBHOOK_SECRET")
}

func (t *trigger) checkPayload(payload string) ([]byte, error) {
	body := []byte(payload)
	var values map[string]string
	if err := json.Unmarshal(body, &values); err != nil {
		return nil, fmt.Errorf("invalid payload, must be a JSON object with string values only: %v", err)
	}
	return body, nil
}
