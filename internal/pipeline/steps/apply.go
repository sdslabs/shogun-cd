package pipelineSteps

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/kunalvirwal/shogun-cd/internal/pipeline/triggers"
)

type ApplyStep struct {
	Name        string          `yaml:"name,omitempty"`
	TriggerWhen []triggers.Kind `yaml:"triggerWhen,omitempty"`
	TargetName  string          `yaml:"targetName"` // [TODO]: change this to pointer if needed
	Files       []string        `yaml:"files"`
}

func (*ApplyStep) Type() string {
	return ApplyType
}

func (as *ApplyStep) TriggerKinds() []triggers.Kind {
	return as.TriggerWhen
}

func (as *ApplyStep) TargetInstance() string {
	return as.TargetName
}

func (as *ApplyStep) Validate() error {
	seenTriggers := make(map[triggers.Kind]struct{}, len(as.TriggerWhen))
	for _, trigger := range as.TriggerWhen {
		if !triggers.IsValid(trigger) {
			return fmt.Errorf("invalid triggerWhen value: %s", trigger)
		}
		if _, exists := seenTriggers[trigger]; exists {
			return fmt.Errorf("duplicate triggerWhen value: %s", trigger)
		}
		seenTriggers[trigger] = struct{}{}
	}

	if as.TargetName == "" {
		return errors.New("apply target cannot be empty")
	}
	if len(as.Files) == 0 {
		return errors.New("apply files cannot be empty")
	}
	for j, file := range as.Files {
		if !strings.HasSuffix(file, ".yaml") && !strings.HasSuffix(file, ".yml") && !strings.HasSuffix(file, ".json") {
			return fmt.Errorf("apply has a file with invalid extension at index %d", j)
		}
	}

	return nil
}

func (as *ApplyStep) Execute(ctx context.Context, deps *StepDeps) (string, error) {
	deps.Logger.Log("Executed apply step")

	return "", nil
}
