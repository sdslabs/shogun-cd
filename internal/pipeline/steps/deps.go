package pipelineSteps

import (
	"context"

	"github.com/kunalvirwal/shogun-cd/internal/git"
	"github.com/kunalvirwal/shogun-cd/internal/interpolate"
	"github.com/kunalvirwal/shogun-cd/internal/secrets"
	"github.com/kunalvirwal/shogun-cd/internal/sshclient"
	"github.com/kunalvirwal/shogun-cd/internal/target"
	"github.com/kunalvirwal/shogun-cd/internal/utils"
)

// StepDeps represents dependencies required by pipeline steps.
type StepDeps struct {
	// [TODO] Add SSH
	PipelineName  string
	Logger        utils.Logger
	GitService    git.GitService
	SecretService secrets.SecretService
	Targets       map[string]*target.Target
	Functions     map[string]Function
	Params        map[string]string
	TriggerValues map[string]string
	RunParameters map[string]string
	SSHManager    sshclient.SSHManager
}

func (deps *StepDeps) ResolveString(ctx context.Context, input string) (string, error) {
	// CAUTION: Beware of the order of sources for resolution.
	return interpolate.ResolveString(ctx, input,
		interpolate.FuncSource("secrets", deps.SecretService.FetchSecret),
		interpolate.MapSource("params", deps.Params),
		interpolate.MapSource("payload", deps.TriggerValues),
		interpolate.MapSource("run", deps.RunParameters),
	)
}
