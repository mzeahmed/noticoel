package telegram

import (
	"context"
	"encoding/json"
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

type recordingTransport struct{ text string }

func (rt *recordingTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	var body sendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, err
	}

	rt.text = body.Text

	return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
}

func TestNotifyShowsOrigin(t *testing.T) {
	msg := notifier.Message{Source: "forgejo", Severity: "error", Title: "Build failed", Message: "Details"}

	for repository, want := range map[string]string{
		"":         "forgejo\n[error] Build failed\n\nDetails",
		"acme/app": "forgejo · acme/app\n[error] Build failed\n\nDetails",
	} {
		transport := &recordingTransport{}
		n := New(Config{BotToken: "token", ChatID: "1"})
		n.client.Transport = transport

		msg.Repository = repository

		if result := n.Notify(context.Background(), msg); !result.Success {
			t.Fatalf("unexpected result: %+v", result)
		}

		if transport.text != want {
			t.Errorf("got %q, want %q", transport.text, want)
		}
	}
}
