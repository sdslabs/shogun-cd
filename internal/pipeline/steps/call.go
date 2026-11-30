package pipelineSteps

import (
	"context"
	"fmt"

	"github.com/kunalvirwal/shogun-cd/internal/pipeline/triggers"
)

type CallStep struct {
	Function    string            `yaml:"function"`
	Name        string            `yaml:"name,omitempty"`
	TriggerWhen []triggers.Kind   `yaml:"triggerWhen,omitempty"`
	Params      map[string]string `yaml:"params,omitempty"`
}

func (*CallStep) Type() string {
	return CallType
}

func (cs *CallStep) TriggerKinds() []triggers.Kind {
	return cs.TriggerWhen
}

func (cs *CallStep) Validate() error {
	seenTriggers := make(map[triggers.Kind]struct{}, len(cs.TriggerWhen))
	for _, trigger := range cs.TriggerWhen {
		if !triggers.IsValid(trigger) {
			return fmt.Errorf("invalid triggerWhen value: %s", trigger)
		}
		if _, exists := seenTriggers[trigger]; exists {
			return fmt.Errorf("duplicate triggerWhen value: %s", trigger)
		}
		seenTriggers[trigger] = struct{}{}
	}

	return nil
}

func (cs *CallStep) Execute(ctx context.Context, deps *StepDeps) (string, error) {
	deps.Logger.Log("calling function %s", cs.Name)

	return "", nil
}
