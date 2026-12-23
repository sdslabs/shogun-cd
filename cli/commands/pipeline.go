package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/kunalvirwal/shogun-cd/cli/client"
	"github.com/spf13/cobra"
)

type run struct {
	pipeline string
	values   string
}

type runList struct {
	pipeline string
	runID    uint
}

func newPipelineCommand(f *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pipeline",
		Short: "Pipeline commands",
		Long:  "List and Run Pipelines and List Pipeline Runs",
	}
	cmd.AddCommand(newPipelineListCommand(f))
	cmd.AddCommand(newPipelineRunCommand(f))
	cmd.AddCommand(newPipelineRunListCommand(f))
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

func newPipelineRunCommand(f *Factory) *cobra.Command {
	r := &run{}
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Run a pipeline using flag",
		Long:  "Send pipeline name and values using --pipeline and --values flag respectively",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := client.NewClient(f.getServer(), f.getCredentials(), f.http)
			if err := validateName(r.pipeline); err != nil {
				return err
			}
			values, err := r.checkValues(r.values)
			if err != nil {
				return err
			}
			id, err := c.RunPipeline(r.pipeline, values)
			if err != nil {
				return err
			}
			fmt.Printf("Pipeline run started with name: %s and run id: %d\n", r.pipeline, id)
			return nil
		},
	}
	cmd.Flags().StringVar(&r.pipeline, "pipeline", "", "Name of pipeline to run")
	cmd.Flags().StringVar(&r.values, "values", "{}", "Pipeline Values, JSON object of string values for the pipeline")
	cmd.MarkFlagRequired("pipeline")
	return cmd
}

func (r *run) checkValues(v string) (map[string]string, error) {
	body := []byte(v)
	var values map[string]string
	if err := json.Unmarshal(body, &values); err != nil {
		return nil, fmt.Errorf("invalid values, must be a JSON object with string values only: %v", err)
	}
	return values, nil
}

func newPipelineRunListCommand(f *Factory) *cobra.Command {
	r := &runList{}
	cmd := &cobra.Command{
		Use:   "runs",
		Short: "List pipeline run",
		Long:  "List all runs of a pipeline, or show the details of one run using --id",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := client.NewClient(f.getServer(), f.getCredentials(), f.http)
			if err := validateName(r.pipeline); err != nil {
				return err
			}
			runs, err := c.ListPipelineRun(r.pipeline, r.runID)
			if err != nil {
				return err
			}
			if len(runs) == 0 {
				fmt.Println("No record found")
				return nil
			}
			fmt.Println("Pipeline:", r.pipeline)
			fmt.Println()

			if r.runID != 0 {
				for _, run := range runs {
					success := "-"
					if run.Success != nil {
						success = fmt.Sprint(*run.Success)
					}
					finished := "-"
					if run.FinishedAt != nil {
						finished = run.FinishedAt.Format("2006-01-02 15:04")
					}
					write := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
					fmt.Fprintf(write, "ID\tTrigger Kind\tStatus\tSuccess\tStarted At\tFinished At\n")
					fmt.Fprintf(write, "%d\t%s\t%s\t%s\t%s\t%s\n", run.ID, run.TriggerKind, run.Status, success, run.StartedAt.Format("2006-01-02 15:04"), finished)
					write.Flush()
					fmt.Println()

					stepWrite := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
					fmt.Fprintf(stepWrite, "Step\tType\tStatus\tStarted At\tFinished At\n")
					for _, s := range run.Steps {
						started := "-"
						if !s.StartedAt.IsZero() {
							started = s.StartedAt.Format("2006-01-02 15:04")
						}
						stepFinished := "-"
						if s.FinishedAt != nil {
							stepFinished = s.FinishedAt.Format("2006-01-02 15:04")
						}
						fmt.Fprintf(stepWrite, "%d\t%s\t%s\t%s\t%s\n", s.StepIndex, s.StepType, s.Status, started, stepFinished)
					}
					stepWrite.Flush()

					for _, s := range run.Steps {
						if s.Logs == "" {
							continue
						}
						fmt.Println()
						fmt.Println("Step", s.StepIndex, "("+s.StepType+") logs:")
						fmt.Println(s.Logs)
					}
				}
				return nil
			}
			write := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
			defer write.Flush()
			fmt.Fprintf(write, "ID\tTrigger Kind\tStatus\tSuccess\tStarted At\tFinished At\tSteps\n")
			for _, p := range runs {
				success := "-"
				if p.Success != nil {
					success = fmt.Sprint(*p.Success)
				}
				finished := "-"
				if p.FinishedAt != nil {
					finished = p.FinishedAt.Format("2006-01-02 15:04")
				}
				fmt.Fprintf(write, "%d\t%s\t%s\t%s\t%s\t%s\t%d\n", p.ID, p.TriggerKind, p.Status, success, p.StartedAt.Format("2006-01-02 15:04"), finished, len(p.Steps))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&r.pipeline, "pipeline", "", "Get run info about the pipeline")
	cmd.MarkFlagRequired("pipeline")
	cmd.Flags().UintVar(&r.runID, "id", 0, "Run ID, to show the details of one run")
	return cmd
}
