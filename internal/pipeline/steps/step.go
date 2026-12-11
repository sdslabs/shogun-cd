package pipelineSteps

import (
	"context"
	"fmt"
	"slices"

	"github.com/kunalvirwal/shogun-cd/internal/pipeline/triggers"
	"go.yaml.in/yaml/v3"
)

const (
	MutateType   = "mutate"
	SyncType     = "sync"
	ExecType     = "exec"
	ApplyType    = "apply"
	FunctionType = "function"
)

type StepWrapper struct {
	Name        string          `yaml:"name,omitempty"`
	TriggerWhen []triggers.Kind `yaml:"triggerWhen,omitempty"`
	Step        Step
}

type Step interface {
	// Returns the type of the step as a string
	Type() string
	// Runs the step execution logic
	Execute(ctx context.Context, deps *StepDeps) (string, error)
	// Retruns if the current config for the step is valid or not
	Validate() error
}

func ShouldRunForTrigger(sw StepWrapper, trigger triggers.Kind) bool {
	triggerKinds := sw.TriggerKinds()
	if len(triggerKinds) == 0 {
		return true
	}

	return slices.Contains(triggerKinds, trigger)
}

func (sw *StepWrapper) TriggerKinds() []triggers.Kind {
	return sw.TriggerWhen
}

func (sw *StepWrapper) ValidateTriggers() error {
	seenTriggers := make(map[triggers.Kind]struct{}, len(sw.TriggerWhen))
	for _, trigger := range sw.TriggerWhen {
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

// UnmarshalYAML is an interface hook for custom unmarshaling of StepWrapper
// This function name must be exactly "UnmarshalYAML" to be recognized by the YAML package
func (sw *StepWrapper) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.MappingNode {
		return fmt.Errorf("expected a mapping node")
	}
	for i := 0; i < len(node.Content); i += 2 {
		key, val := node.Content[i].Value, node.Content[i+1]
		switch key {
		case "name":
			if err := val.Decode(&sw.Name); err != nil {
				return err
			}
		case "triggerWhen":
			if err := val.Decode(&sw.TriggerWhen); err != nil {
				return err
			}
		default:
			if sw.Step != nil {
				return fmt.Errorf("multiple step types: %s and %s", sw.Step.Type(), key)
			}
			step := newStep(key)
			if err := val.Decode(step); err != nil {
				return err
			}
			sw.Step = step
		}
	}
	if sw.Step == nil {
		return fmt.Errorf("step is missing a type")
	}
	return nil
}

func newStep(stepType string) Step {
	var step Step
	switch stepType {
	case MutateType:
		step = &MutateStep{}
	case SyncType:
		step = &SyncStep{}
	case ExecType:
		step = &ExecStep{}
	case ApplyType:
		step = &ApplyStep{}
	default:
		// Handle Plugins in this case itself
		step = &FunctionStep{Function: stepType}
	}

	return step
}

// MarshalYAML is an interface hook for custom marshaling of StepWrapper
// This function name must be exactly "MarshalYAML" to be recognized by the YAML package
// Currently MarshalYAML is not used anywhere in the codebase, but is added for the sake of completeness
func (sw StepWrapper) MarshalYAML() (any, error) {
	if sw.Step == nil {
		return nil, fmt.Errorf("cannot marshal nil step")
	}

	// Return the step envelope: common metadata alongside the single type key
	envelope := map[string]any{}

	if sw.Step.Type() == FunctionType {
		envelope[sw.Step.(*FunctionStep).Function] = sw.Step
	} else {
		envelope[sw.Step.Type()] = sw.Step
	}

	if sw.Name != "" {
		envelope["name"] = sw.Name
	}
	if len(sw.TriggerWhen) > 0 {
		envelope["triggerWhen"] = sw.TriggerWhen
	}

	return envelope, nil
}
