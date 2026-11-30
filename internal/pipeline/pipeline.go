package pipeline

import pipelineSteps "github.com/kunalvirwal/shogun-cd/internal/pipeline/steps"

type Kind string
type TriggerKind string

const (
	PipelineKind          Kind        = "Pipeline"
	WebhookTriggerKind    TriggerKind = "Webhook"
	GitChangesTriggerKind TriggerKind = "GitChanges"
	UITriggerKind         TriggerKind = "UITrigger"
)

func IsValidTriggerKind(kind string) bool {
	switch TriggerKind(kind) {
	case WebhookTriggerKind, GitChangesTriggerKind, UITriggerKind:
		return true
	default:
		return false
	}
}

type Pipeline struct {
	ApiVersion string   `yaml:"apiVersion"`
	Kind       Kind     `yaml:"kind"`
	Metadata   Metadata `yaml:"metadata"`
	Spec       Spec     `yaml:"spec"`
}

type Metadata struct {
	Name    string `yaml:"name"`
}

type Spec struct {
	Enabled bool   `yaml:"enabled"`
	Triggers []Trigger                   `yaml:"triggers"`
	Steps    []pipelineSteps.StepWrapper `yaml:"steps"`
}

type Trigger struct {
	Type  string   `yaml:"type"`
	Paths []string `yaml:"paths,omitempty"`
}

func (p *Pipeline) SupportsTrigger(kind TriggerKind) bool {
	for _, trigger := range p.Spec.Triggers {
		if trigger.Type == string(kind) {
			return true
		}
	}

	return false
}
