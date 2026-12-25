package telegram

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/mzeahmed/noticoel/internal/notifier"
)

type failingTransport struct{}

func (failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("connection refused")
}

func TestNotifyErrorDoesNotLeakToken(t *testing.T) {
	// The second token makes the URL itself invalid.
	for _, token := range []string{"secret-token", "secret-token\n"} {
		n := New(Config{BotToken: token, ChatID: "1"})
		n.client.Transport = failingTransport{}

		result := n.Notify(context.Background(), notifier.Message{})

		if result.Success || result.Error == nil {
			t.Fatalf("expected an error, got %+v", result)
		}

		if strings.Contains(result.Error.Error(), "secret-token") {
			t.Errorf("error leaks the bot token: %v", result.Error)
		}
	}
}
