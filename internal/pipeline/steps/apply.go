package pipelineSteps

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

type ApplyStep struct {
	TargetName string   `yaml:"targetName"` // [TODO]: change this to pointer if needed
	Files      []string `yaml:"files"`
}

func (*ApplyStep) Type() string {
	return ApplyType
}

func (as *ApplyStep) TargetInstance() string {
	return as.TargetName
}

func (as *ApplyStep) Validate() error {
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
