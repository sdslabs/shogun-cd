package manifest

const APIVersion = "shogun.dev/v2"

type Kind string

const (
	Pipeline Kind = "Pipeline"
	Target   Kind = "Target"
	Function Kind = "Function"
)

func IsValid(kind Kind) bool {
	switch kind {
	case Pipeline, Target, Function:
		return true
	default:
		return false
	}
}
