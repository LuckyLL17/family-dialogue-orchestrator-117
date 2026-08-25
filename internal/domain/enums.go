package domain

const (
	TopicDraft        = "draft"
	TopicActive       = "active"
	TopicArchived     = "archived"
	ResponseDraft     = "draft"
	ResponseConfirmed = "confirmed"
	ResponseWithdrawn = "withdrawn"
	TaskQueued        = "queued"
	TaskRunning       = "running"
	TaskSucceeded     = "succeeded"
	TaskFailed        = "failed"
)

type Sensitivity int

const (
	SensitivityLight Sensitivity = 1
	SensitivityWarm  Sensitivity = 2
	SensitivityDeep  Sensitivity = 3
)

func (s Sensitivity) String() string {
	switch s {
	case SensitivityDeep:
		return "deep"
	case SensitivityWarm:
		return "warm"
	default:
		return "light"
	}
}
