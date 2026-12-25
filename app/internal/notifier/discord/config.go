package discord

type Config struct {
	Enabled bool

	// Webhook is the default channel's, used when the event names no channel
	// and no route matches.
	Webhook string
	Routes  []Route

	// Channels maps the channels an event can target to their webhook.
	// Names are lowercase, with "_" instead of "-".
	Channels map[string]string
}
