package pipelineSteps

import (
	"context"
	"strings"
)

// Interface required to execute a function
type Function interface {
	Name() string
	Enabled() bool
	Steps() []StepWrapper
	ResolveParams(provided map[string]string) (map[string]string, error)
}

type FunctionStep struct {
	Function string            `yaml:"-"`
	Params   map[string]string `yaml:",inline"`
}

func (*FunctionStep) Type() string {
	return FunctionType
}

func (cs *FunctionStep) Validate() error {
	return nil
}

func (cs *FunctionStep) Execute(ctx context.Context, deps *StepDeps) (string, error) {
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
