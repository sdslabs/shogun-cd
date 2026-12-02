package pipelineSteps

import (
	"context"
	"fmt"
	"strings"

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
	var output string

	fn, ok := deps.Functions[strings.ToLower(cs.Function)]
	if !ok {
		return deps.Logger.LogShogunError(output, "Function not found: %s", cs.Function)
	}

	if !fn.Enabled() {
		return deps.Logger.LogShogunError(output, "Function %s is disabled", cs.Function)
	}

	params, err := fn.ResolveParams(cs.Params)
	if err != nil {
		return deps.Logger.LogShogunError(output, "Failed to resolve params: %v", err)
	}

	for k, v := range params {
		resolved, err := deps.ResolveString(ctx, v)
		if err != nil {
			return deps.Logger.LogShogunError(output, "Failed to resolve variable(s) in the param %s: %v", k, err)
		}
		params[k] = resolved
	}

	// create a copy of deps along with resolved params so that other steps in the pipeline can't access the params
	nested := *deps
	nested.Params = params

	for i, sw := range fn.Steps() {
		out, err := sw.Step.Execute(ctx, &nested)
		output += out
		if err != nil {
			return deps.Logger.LogShogunError(output, "Function %s step %d failed: %v", cs.Function, i+1, err)
		}
	}

	return output, nil
}
