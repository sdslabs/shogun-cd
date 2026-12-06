package commands

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/kunalvirwal/shogun-cd/cli/client"
	"github.com/spf13/cobra"
)

var webhookCommand = &cobra.Command{
	Use:   "hook",
	Short: "Webhook Commands",
	Long:  "Trigger, Create, Delete, List, Activate and Deactivate Webhooks",
}

var webhookTriggerCommand = &cobra.Command{
	Use:   "trigger <slug>",
	Short: "Trigger a webhook using slug",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		slug := args[0]
		secret, err := getSecret()
		if err != nil {
			return err
		}
		body, err := checkPayload(triggerPayload)
		if err != nil {
			return err
		}
		url := getServer() + "/hook/" + slug
		if err := client.TriggerWebhook(url, body, secret); err != nil {
			return err
		}
		fmt.Println("Webhook triggered: pipeline run started")
		return nil
	},
}

var triggerSecret string
var triggerPayload string

func init() {
	webhookTriggerCommand.Flags().StringVar(&triggerSecret, "secret", "", "Webhook secret (env=SHOGUN_WEBHOOK_SECRET)")
	webhookTriggerCommand.Flags().StringVar(&triggerPayload, "payload", "{}", "Webhook payload, JSON object of string values for the pipeline")
	webhookCommand.AddCommand(webhookTriggerCommand)
	rootCommand.AddCommand(webhookCommand)
}

func getSecret() (string, error) {
	if triggerSecret != "" {
		return triggerSecret, nil
	}
	if env := os.Getenv("SHOGUN_WEBHOOK_SECRET"); env != "" {
		return env, nil
	}
	return "", fmt.Errorf("webhook secret required: use --secret or set SHOGUN_WEBHOOK_SECRET")
}

func checkPayload(payload string) ([]byte, error) {
	body := []byte(payload)
	var values map[string]string
	if err := json.Unmarshal(body, &values); err != nil {
		return nil, fmt.Errorf("invalid payload, must be a JSON object with string values only: %v", err)
	}
	return body, nil
}
