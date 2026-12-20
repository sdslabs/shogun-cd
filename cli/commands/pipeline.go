package commands

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/kunalvirwal/shogun-cd/cli/client"
	"github.com/spf13/cobra"
)

func newPipelineCommand(f *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pipeline",
		Short: "Pipeline commands",
		Long:  "List and Run Pipelines and List Pipeline Runs",
	}
	cmd.AddCommand(newPipelineListCommand(f))
	return cmd
}

func newPipelineListCommand(f *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all pipelines",
		RunE: func(cmd *cobra.Command, args []string) error {
			c := client.NewClient(f.getServer(), f.getCredentials(), f.http)
			pipelines, err := c.ListAllPipelines()
			if err != nil {
				return err
			}
			if len(pipelines) == 0 {
				fmt.Println("No record found")
				return nil
			}
			write := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
			defer write.Flush()
			fmt.Fprintf(write, "Name\tEnabled\tRun ID\tTrigger Kind\tStatus\tSuccess\tStarted At\tFinished At\n")
			for _, p := range pipelines {
				switch {
				case p.LastRun != nil && p.LastRun.Success != nil:
					fmt.Fprintf(write, "%s\t%t\t%d\t%s\t%s\t%t\t%s\t%s\n", p.Name, p.Enabled, p.LastRun.ID, p.LastRun.TriggerKind, p.LastRun.Status, *p.LastRun.Success, p.LastRun.StartedAt.Format("2006-01-02 15:04"), p.LastRun.FinishedAt.Format("2006-01-02 15:04"))
				case p.LastRun != nil && p.LastRun.Success == nil:
					fmt.Fprintf(write, "%s\t%t\t%d\t%s\t%s\t-\t%s\t-\n", p.Name, p.Enabled, p.LastRun.ID, p.LastRun.TriggerKind, p.LastRun.Status, p.LastRun.StartedAt.Format("2006-01-02 15:04"))
				default:
					fmt.Fprintf(write, "%s\t%t\t-\t-\t-\t-\t-\t-\n", p.Name, p.Enabled)
				}
			}
			return nil
		},
	}
	return cmd
}
