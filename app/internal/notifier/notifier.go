package notifier

import "context"

// Message is the notifier-facing view of an event: just enough to route
// and compose a notification, decoupled from the event module's own Event
// type so notifier/dispatcher never depends on it (event.Service depends
// on dispatcher, not the other way around).
type Message struct {
	// Instance names the Noticoel server sending the notification. Empty
	// when it isn't configured.
	Instance string

	Source   string
	Category string
	Type     string
	Severity string
	Title    string
	Message  string

	// Repository is the repository or project the event is about. Empty
	// when the producer didn't provide one.
	Repository string

	// DiscordChannel is the Discord channel targeted by the producer.
	// Empty leaves the choice to the Discord routes, then to the
	// dispatcher.
	DiscordChannel string
}

// Origin tells the reader where the notification comes from: the source,
// preceded by the Noticoel instance and followed by the repository when
// there is one, e.g. "[local] github · acme/app".
func (m Message) Origin() string {
	origin := m.Source

	if m.Instance != "" {
		origin = "[" + m.Instance + "] " + origin
	}

	if m.Repository != "" {
		origin += " · " + m.Repository
	}

	return origin
}

// Validator is implemented by notifiers that can tell, before the event is
// accepted, that a message isn't deliverable as requested.
type Validator interface {
	Validate(msg Message) error
}

// Claimer is implemented by notifiers an event can be meant for
// specifically, e.g. because it names one of their channels. A claimed
// message only goes to the notifiers claiming it.
type Claimer interface {
	Claims(msg Message) bool
}

type Notifier interface {
	Name() string

	Notify(
		ctx context.Context,
		msg Message,
	) Result
}
