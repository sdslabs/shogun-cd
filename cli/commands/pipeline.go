package commands

import "github.com/spf13/cobra"

func newPipelineCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pipeline",
		Short: "Pipeline commands",
		Long:  "List and Run Pipelines and List Pipeline Runs",
	}
	return cmd
}
