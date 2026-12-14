package triggers

type Kind string

const (
	Webhook     Kind = "Webhook"
	UITrigger   Kind = "UITrigger"
	GitChanges  Kind = "GitChanges"
	CronTrigger Kind = "CronTrigger"
)

func IsValid(kind Kind) bool {
	switch kind {
	case Webhook, UITrigger, GitChanges, CronTrigger:
		return true
	default:
		return false
	}
}
