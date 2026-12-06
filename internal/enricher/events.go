package enricher

type EventKind int

const (
	EventStarted EventKind = iota + 1
	EventProviderStarted
	EventMissingCredential
	EventRetrying
	EventRateLimited
	EventProviderFailed
	EventCompleted
)

type Event struct {
	Kind       EventKind
	Provider   string
	Count      int
	Credential string
	Err        error
}

func emit(onEvent func(Event), event Event) {
	if onEvent != nil {
		onEvent(event)
	}
}
