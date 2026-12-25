package notifier

import "context"

// Message is the notifier-facing view of an event: just enough to route
// and compose a notification, decoupled from the event module's own Event
// type so notifier/dispatcher never depends on it (event.Service depends
// on dispatcher, not the other way around).
type Message struct {
	Source   string
	Category string
	Type     string
	Severity string
	Title    string
	Message  string

	// Repository is the repository or project the event is about. Empty
	// when the producer didn't provide one.
	Repository string
}

// Origin tells the reader where the notification comes from: the source,
// followed by the repository when there is one.
func (m Message) Origin() string {
	if m.Repository == "" {
		return m.Source
	}

	return m.Source + " · " + m.Repository
}

type Notifier interface {
	Name() string

	Notify(
		ctx context.Context,
		msg Message,
	) Result
}
