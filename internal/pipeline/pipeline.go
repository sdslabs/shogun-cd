package pipeline

import (
	pipelineSteps "github.com/kunalvirwal/shogun-cd/internal/pipeline/steps"
	"github.com/kunalvirwal/shogun-cd/internal/pipeline/triggers"
)

type Kind string

const (
	PipelineKind Kind = "Pipeline"
)

type Pipeline struct {
	ApiVersion string   `yaml:"apiVersion"`
	Kind       Kind     `yaml:"kind"`
	Metadata   Metadata `yaml:"metadata"`
	Spec       Spec     `yaml:"spec"`
}

type Metadata struct {
	Name string `yaml:"name"`
}

type Spec struct {
	Enabled  bool                        `yaml:"enabled"`
	Triggers []Trigger                   `yaml:"triggers"`
	Steps    []pipelineSteps.StepWrapper `yaml:"steps"`
}

type Trigger struct {
	Type  triggers.Kind `yaml:"type"`
	Paths []string      `yaml:"paths,omitempty"`
}

func (p *Pipeline) SupportsTrigger(kind triggers.Kind) bool {
	for _, trigger := range p.Spec.Triggers {
		if trigger.Type == kind {
			return true
		}
	}

	return false
}
