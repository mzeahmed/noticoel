package discord

type Config struct {
	Enabled bool

	// Webhook is the default channel's, used when no route matches.
	Webhook string
	Routes  []Route
}
