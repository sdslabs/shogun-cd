package orchestrator

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/kunalvirwal/shogun-cd/internal/function"
	"github.com/kunalvirwal/shogun-cd/internal/manifest"
	pipelineSteps "github.com/kunalvirwal/shogun-cd/internal/pipeline/steps"
	"go.yaml.in/yaml/v3"
)

type Meta struct {
	APIVersion string        `yaml:"apiVersion"`
	Kind       manifest.Kind `yaml:"kind"`
}

// RunIndexer runs the indexing process for pipelines and targets and stores them in the orchestrator's atomic maps
// Indexer exits if there is any error while indexing the repo
// Indexer aquires a write lock on the git repo while indexing
func (o *orchestrator) RunIndexer() {
	o.logger.LogInfo("Running Indexer...")

	// Take pipline lock prior to repo lock to avoid deadlocks
	// Similar order should be followed in other places where both locks are taken like mutate steps in pipeline execution
	o.mu.Lock()
	defer o.mu.Unlock()

	// Repo RLock so that the repo can't update while indexing
	o.gitService.RLockRepo()
	defer o.gitService.RUnlockRepo()

	pm := make(PipelineMap)
	tm := make(TargetMap)
	fm := make(FunctionMap)

	root := o.gitService.GetRepoRoot()

	commonParser := func(path string) error {

		f, err := os.ReadFile(path)
		if err != nil {
			o.logger.LogNewError("Failed to read file %s: %v", path, err)
			return nil // ignore invalid yamls
		}

		var m Meta
		if err := yaml.Unmarshal(f, &m); err != nil {
			o.logger.Log("Failed to unmarshal meta from file %s: %v", path, err)
			return nil // ignore invalid yamls
		}

		if m.APIVersion != manifest.APIVersion {
			o.logger.Log("Ignoring file %s", path)
			return nil // ignore non-shogun yamls
		}

		switch m.Kind {
		case manifest.Pipeline:
			p := o.pipelineService.LoadPipeline(f)
			if p != nil {
				name := p.Metadata.Name
				if _, exists := pm[name]; exists {
					return fmt.Errorf("duplicate pipeline name %q", name)
				}
				pm[name] = p
			} else {
				return fmt.Errorf("Invalid pipeline definition %s", path)
			}

		case manifest.Target:
			t := o.targetService.LoadTarget(f)
			if t != nil {
				// Targets are uniquely identified by their lowercase names and no duplicates allowed
				name := strings.ToLower(t.Metadata.Name)
				if _, exists := tm[name]; exists {
					return fmt.Errorf("duplicate target name %q", name)
				}
				tm[name] = t
			} else {
				return fmt.Errorf("Invalid target definition %s", path)
			}

		case manifest.Function:
			fn := function.LoadFunction(f, o.logger)

			if fn != nil {
				name := fn.Metadata.Name
				if _, exists := fm[name]; exists {
					return fmt.Errorf("duplicate function name %q", name)
				}
				fm[name] = fn
			} else {
				return fmt.Errorf("Invalid function definition %s", path)
			}
		}

		return nil

	}

	// If any error is encountered in walking or parsing, walking will stop and no change in state will occur
	err := walkRepo(root, commonParser)
	if err != nil {
		o.logger.LogNewError("Error Indexing repo: %v", err)
		return
	}

	// Validate function refs in function definitions
	for name, fn := range fm {
		warn, err := validateFunctionRefs(fn.Spec.Steps, fm)
		if err != nil {
			o.logger.LogNewError("function %q: %v", name, err)
			return
		}

		if len(warn) > 0 {
			o.logger.LogInfo("[WARN] function %q: %v", name, strings.Join(warn, "\n"))
		}
	}

	// Check for cycles in functions
	if err := validateFunctionCycles(fm); err != nil {
		o.logger.LogNewError("function dependency cycle: %v", err)
		return
	}

	// Validate function refs in pipeline definitions
	for name, p := range pm {
		warn, err := validateFunctionRefs(p.Spec.Steps, fm)
		if err != nil {
			o.logger.LogNewError("pipeline %q: %v", name, err)
			return
		}

		if len(warn) > 0 {
			o.logger.LogInfo("[WARN] pipeline %q: %v", name, strings.Join(warn, "\n"))
		}
	}

	// Now I need to just atomically swap the pointers
	o.Pipelines.Store(&pm)
	o.Targets.Store(&tm)
	o.Functions.Store(&fm)

	o.logger.LogInfo("Indexing completed. Pipelines: %d, Targets: %d, Functions: %d", len(pm), len(tm), len(fm))

}

// WalkRepo walks through the repo and uses the provided callback to process yaml files
func walkRepo(root string, callback func(path string) error) error {

	// This handler calls callback for each yaml file found
	handler := func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}

		ext := filepath.Ext(d.Name())
		if ext != ".yaml" && ext != ".yml" {
			return nil
		}

		// Read the file and check if it's a Pipeline or Target
		return callback(path)
	}

	return filepath.WalkDir(root, handler)
}

// Checks the existence of functions invoked within the steps
func validateFunctionRefs(steps []pipelineSteps.StepWrapper, fm FunctionMap) (warnings []string, err error) {
	for i, step := range steps {
		fs, ok := step.Step.(*pipelineSteps.FunctionStep)

		if !ok {
			continue
		}

		fn, exists := fm[fs.Function]
		if !exists {
			return warnings, fmt.Errorf("step %d references unknown function %q", i+1, fs.Function)
		}

		// Check for invalid params in function invokation
		count := 0
		for _, param := range fn.Spec.Params {
			_, exists := fs.Params[param.Name]
			if exists {
				count++
			}
		}

		// Extra params passed while invoking
		if count != len(fs.Params) {
			warnings = append(warnings, fmt.Sprintf("function %s at step %d defines extra parameters", fs.Function, i+1))
		}
	}

	return warnings, nil
}
