package function

import (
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
