package pipelineSteps

import "context"

type ApplyStep struct {
	Name        string   `yaml:"name,omitempty"`
	TriggerWhen []string `yaml:"triggerWhen,omitempty"`
	TargetName  string   `yaml:"targetName"` // [TODO]: change this to pointer if needed
	Files       []string `yaml:"files"`
}

func (*ApplyStep) Type() string {
	return ApplyType
}

func (as *ApplyStep) TriggerKinds() []string {
	return as.TriggerWhen
}

func (as *ApplyStep) TargetInstance() string {
	return as.TargetName
}

func (as *ApplyStep) Execute(ctx context.Context, deps *StepDeps) (string, error) {
	deps.Logger.Log("Executed apply step")

	return "", nil
}
