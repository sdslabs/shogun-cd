package pipeline

import (
	"context"

	"github.com/kunalvirwal/shogun-cd/internal/git"
	pipelineSteps "github.com/kunalvirwal/shogun-cd/internal/pipeline/steps"
	"github.com/kunalvirwal/shogun-cd/internal/pipeline/triggers"
	"github.com/kunalvirwal/shogun-cd/internal/secrets"
	"github.com/kunalvirwal/shogun-cd/internal/store"
	"github.com/kunalvirwal/shogun-cd/internal/target"
	"github.com/kunalvirwal/shogun-cd/internal/utils"
)

type PipelineService interface {
	// Loads a pipeline from the specified yaml file path
	LoadPipeline(f []byte) *Pipeline
	// Creates a persistent pipeline run before its execution starts.
	CreatePipelineRun(ctx context.Context, pipelineName string, trigger triggers.Kind) (uint, error)
	// Executes the given pipeline with the specified trigger
	ExecutePipeline(runID uint, pipeline *Pipeline, trigger triggers.Kind, targets map[string]*target.Target, functions map[string]pipelineSteps.Function, variables map[string]string) bool
}

type Service struct {
	logger        utils.Logger
	gitService    git.GitService
	secretService secrets.SecretService
	store         store.PipelineStore
}

func NewPipelineService(logger utils.Logger, gitService git.GitService, secretService secrets.SecretService, store store.PipelineStore) *Service {
	return &Service{
		logger:        logger,
		gitService:    gitService,
		secretService: secretService,
		store:         store,
	}
}
