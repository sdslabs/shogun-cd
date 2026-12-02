package pipelineSteps

// Interface required to execute a function
type Function interface {
	Name() string
	Enabled() bool
	Steps() []StepWrapper
	ResolveParams(provided map[string]string) (map[string]string, error)
}
