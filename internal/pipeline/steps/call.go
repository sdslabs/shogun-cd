package pipelineSteps

import (
	"context"
	"strings"
)

type CallStep struct {
	Function string            `yaml:"function"`
	Params   map[string]string `yaml:"params,omitempty"`
}

func (*CallStep) Type() string {
	return CallType
}

func (cs *CallStep) Validate() error {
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
