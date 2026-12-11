package pipeline

import (
	"regexp"

	"github.com/kunalvirwal/shogun-cd/internal/manifest"
	pipelineSteps "github.com/kunalvirwal/shogun-cd/internal/pipeline/steps"
	"github.com/kunalvirwal/shogun-cd/internal/pipeline/triggers"
	"go.yaml.in/yaml/v3"
)

var pipelineNameRegex = regexp.MustCompile("^[a-z0-9_-]+$")

func (p *Service) LoadPipeline(f []byte) *Pipeline {

	var pipeline Pipeline
	if err := yaml.Unmarshal(f, &pipeline); err != nil {
		p.logger.LogNewError("failed to unmarshal pipeline YAML: %v", err)
		return nil
	}

	// [TODO]: Validate the pipeline structure here if needed
	if !p.validatePipeline(&pipeline) {
		return nil
	}

	for i, sw := range pipeline.Spec.Steps {
		p.logger.Log("Step %d: Type=%s, Details=%+v", i+1, sw.Step.Type(), sw.Step)
	}
	p.logger.LogInfo("Pipeline %v loaded successfully", pipeline.Metadata.Name)

	return &pipeline
	// [TODO]: Further processing of the loaded pipeline, store into DB and all
}

func (p *Service) validatePipeline(pipeline *Pipeline) bool {
	// [TODO]: Implement validation logic
	if pipeline.APIVersion != manifest.APIVersion {
		p.logger.LogNewError("invalid apiVersion: %s", pipeline.APIVersion)
		return false
	}
	if pipeline.Kind != manifest.Pipeline {
		p.logger.LogNewError("invalid kind: %s", pipeline.Kind)
		return false
	}
	// [TODO]: Check is name is unique
	if pipeline.Metadata.Name == "" {
		p.logger.LogNewError("metadata.name cannot be empty")
		return false
	}
	if !pipelineNameRegex.MatchString(pipeline.Metadata.Name) {
		p.logger.LogNewError("invalid name format for pipeline: %s", pipeline.Metadata.Name)
		return false
	}

	if len(pipeline.Spec.Triggers) == 0 {
		p.logger.LogNewError("pipeline must have at least one trigger defined")
		return false
	}
	seenPipelineTriggers := make(map[triggers.Kind]struct{}, len(pipeline.Spec.Triggers))
	for _, trigger := range pipeline.Spec.Triggers {
		if !triggers.IsValid(trigger.Type) {
			p.logger.LogNewError("invalid trigger type: %s", trigger.Type)
			return false
		}
		if _, exists := seenPipelineTriggers[trigger.Type]; exists {
			p.logger.LogNewError("duplicate trigger type: %s", trigger.Type)
			return false
		}
		seenPipelineTriggers[trigger.Type] = struct{}{}

		if trigger.Type == triggers.GitChanges {
			if len(trigger.Paths) == 0 {
				p.logger.LogNewError("git_changes trigger must specify atleast one path")
				return false
			}
		} else if len(trigger.Paths) != 0 {
			p.logger.LogNewError("%s trigger cannot specify paths", trigger.Type)
			return false
		}
	}

	for i, sw := range pipeline.Spec.Steps {
		if sw.Step == nil {
			p.logger.LogNewError("step %d is nil", i+1)
			return false
		}

		switch sw.Step.Type() {
		case pipelineSteps.MutateType, pipelineSteps.SyncType, pipelineSteps.ExecType, pipelineSteps.ApplyType, pipelineSteps.FunctionType:
			if err := sw.ValidateTriggers(); err != nil {
				p.logger.LogNewError("step %d %s", i+1, err.Error())
				return false
			}

			if err := sw.Step.Validate(); err != nil {
				p.logger.LogNewError("step %d %s", i+1, err.Error())
				return false
			}

			for _, trigger := range sw.TriggerKinds() {
				if !pipeline.SupportsTrigger(trigger) {
					p.logger.LogNewError("step %d references trigger %s which is not declared by the pipeline", i+1, trigger)
					return false
				}
			}

		default:
			p.logger.LogNewError("step %d has unknown type: %s", i+1, sw.Step.Type())
			return false
		}

	}

	return true
}
