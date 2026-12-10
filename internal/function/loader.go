package function

import (
	"regexp"

	"github.com/kunalvirwal/shogun-cd/internal/manifest"
	pipelineSteps "github.com/kunalvirwal/shogun-cd/internal/pipeline/steps"
	"github.com/kunalvirwal/shogun-cd/internal/utils"
	"go.yaml.in/yaml/v3"
)

var functionNameRegex = regexp.MustCompile("^[a-zA-Z0-9_-]+$")

func LoadFunction(f []byte, logger utils.Logger) *Function {
	var function Function
	if err := yaml.Unmarshal(f, &function); err != nil {
		logger.LogNewError("failed to unmarshal function YAML: %v", err)
		return nil
	}

	if !validateFunction(&function, logger) {
		return nil
	}

	for i, sw := range function.Spec.Steps {
		logger.Log("Step %d: Type=%s, Details=%+v", i+1, sw.Step.Type(), sw.Step)
	}
	logger.LogInfo("Function %v loaded successfully", function.Metadata.Name)

	return &function
}

func validateFunction(function *Function, logger utils.Logger) bool {
	if !functionNameRegex.MatchString(function.Name()) {
		logger.LogNewError("invalid name format for function: %s", function.Name())
		return false
	}

	// [TODO]: Implement validation logic
	if function.APIVersion != manifest.APIVersion {
		logger.LogNewError("invalid apiVersion: %s", function.APIVersion)
		return false
	}
	if function.Kind != manifest.Function {
		logger.LogNewError("invalid kind: %s", function.Kind)
		return false
	}
	// [TODO]: Check is name is unique
	if function.Metadata.Name == "" {
		logger.LogNewError("metadata.name cannot be empty")
		return false
	}

	for i, sw := range function.Spec.Steps {
		if sw.Step == nil {
			logger.LogNewError("step %d is nil", i+1)
			return false
		}

		switch sw.Step.Type() {
		case pipelineSteps.MutateType, pipelineSteps.SyncType, pipelineSteps.ExecType, pipelineSteps.ApplyType, pipelineSteps.FunctionType:
			if err := sw.ValidateTriggers(); err != nil {
				logger.LogNewError("step %d %s", i+1, err.Error())
				return false
			}

			if err := sw.Step.Validate(); err != nil {
				logger.LogNewError("step %d %s", i+1, err.Error())
				return false
			}

		default:
			logger.LogNewError("step %d has unknown type: %s", i+1, sw.Step.Type())
			return false
		}

	}
	return true
}
