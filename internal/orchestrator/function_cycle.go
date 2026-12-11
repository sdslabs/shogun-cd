package orchestrator

import (
	"fmt"
	"slices"
	"strings"

	pipelineSteps "github.com/kunalvirwal/shogun-cd/internal/pipeline/steps"
)

const (
	white, grey, black = 0, 1, 2
)

// Finds and reports function names used in the steps
func functionRefs(steps []pipelineSteps.StepWrapper) []string {
	var refs []string

	for _, sw := range steps {
		if fs, ok := sw.Step.(*pipelineSteps.FunctionStep); ok {
			refs = append(refs, fs.Function)
		}
	}
	return refs
}

// Uses Tri-color DFS marking to check if a cycle exists between function refs
func validateFunctionCycles(fm FunctionMap) error {
	colorMap := make(map[string]int, len(fm)) // default white
	stack := []string{}

	// Tri-color Marking DFS Helper
	var visit func(name string) error
	visit = func(name string) error {
		colorMap[name] = grey
		stack = append(stack, name)

		for _, ref := range functionRefs(fm[name].Steps()) {
			fn, exists := fm[ref]
			if !exists {
				continue
			}

			switch colorMap[fn.Name()] {
			case grey:
				// Cycle detected
				i := slices.Index(stack, ref)
				cycle := append(append([]string{}, stack[i:]...), ref)
				return fmt.Errorf("%s", strings.Join(cycle, " -> "))
			case white:
				// Not processed
				if err := visit(fn.Name()); err != nil {
					return err
				}
			case black:
				// Already processed and no cycles found
				continue
			}
		}

		colorMap[name] = black
		stack = stack[:len(stack)-1]
		return nil
	}

	for _, fn := range fm {
		if colorMap[fn.Name()] == white {
			if err := visit(fn.Name()); err != nil {
				return err
			}
		}
	}
	return nil
}
