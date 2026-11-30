package triggers

type Kind string

const (
	Webhook    Kind = "Webhook"
	UITrigger  Kind = "UITrigger"
	GitChanges Kind = "GitChanges"
)

func IsValid(kind Kind) bool {
	switch kind {
	case Webhook, UITrigger, GitChanges:
		return true
	default:
		return false
	}
}
