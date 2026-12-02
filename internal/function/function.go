package function

import (
	"fmt"

	"github.com/kunalvirwal/shogun-cd/internal/manifest"
	pipelineSteps "github.com/kunalvirwal/shogun-cd/internal/pipeline/steps"
)

type Function struct {
	APIVersion string        `yaml:"apiVersion"`
	Kind       manifest.Kind `yaml:"kind"`
	Metadata   Metadata      `yaml:"metadata"`
	Spec       Spec          `yaml:"spec"`
}

type Metadata struct {
	Name string `yaml:"name"`
}

type Spec struct {
	Enabled bool                        `yaml:"enabled"`
	Params  []Param                     `yaml:"params"`
	Steps   []pipelineSteps.StepWrapper `yaml:"steps"`
}

type Param struct {
	Name     string `yaml:"name"`
	Required bool   `yaml:"required,omitempty"`
	Default  string `yaml:"default,omitempty"`
}

func (f *Function) Name() string {
	return f.Metadata.Name
}

func (f *Function) Enabled() bool {
	return f.Spec.Enabled
}

func (f *Function) Steps() []pipelineSteps.StepWrapper {
	return f.Spec.Steps
}

func (f *Function) ResolveParams(provided map[string]string) (map[string]string, error) {
	params := make(map[string]string, len(f.Spec.Params))

	for _, param := range f.Spec.Params {
		val, found := provided[param.Name]

		if !found {
			if param.Default == "" {
				return nil, fmt.Errorf("parameter %s required", param.Name)
			}
			
			params[param.Name] = param.Default
		}

		if param.Default != "" && val == "" {
			params[param.Name] = param.Default
		} else {
			params[param.Name] = val
		}
	}

	fmt.Printf("PARAMS BEFORE: %v\n", provided)
	fmt.Printf("PARAMS AFTER: %v\n", params)

	return params, nil
}
