package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var webhookCommand = &cobra.Command{
	Use:   "hook",
	Short: "Webhook Commands",
	Long:  "Trigger, Create, Delete, List, Activate and Deactivate Webhooks",
}

var webhookTriggerCommand = &cobra.Command{
	Use:   "trigger <slug> ",
	Short: "Trigger a webhook using slug",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		slug := args[0]
		_, err := getSecret()
		if err != nil {
			return err
		}
		url := getServer() + "/hook/" + slug
		fmt.Println("POST", url)
		return nil
	},
}

var triggerSecret string

func init() {
	webhookTriggerCommand.Flags().StringVar(&triggerSecret, "secret", "", "Webhook secret (env=SHOGUN_WEBHOOK_SECRET)")
	webhookCommand.AddCommand(webhookTriggerCommand)
	rootCommand.AddCommand(webhookCommand)
}

func getSecret() (string, error) {
	if triggerSecret != "" {
		return triggerSecret, nil
	}
	env := os.Getenv("SHOGUN_WEBHOOK_SECRET")
	if env != "" {
		return env, nil
	}
	return "", fmt.Errorf("webhook secret required")
}
