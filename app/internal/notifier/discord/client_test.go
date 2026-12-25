package discord

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/mzeahmed/noticoel/internal/notifier"
)

func TestNotifySendsEmbed(t *testing.T) {
	var (
		method, contentType string
		body                []byte
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		contentType = r.Header.Get("Content-Type")
		body, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	result := New(Config{Webhook: srv.URL}).Notify(context.Background(), notifier.Message{
		Source:     "forgejo",
		Repository: "acme/app",
		Severity:   "error",
		Title:      "Build failed",
		Message:    "@everyone " + strings.Repeat("é", 5000),
	})

	if !result.Success || result.Notifier != "discord" {
		t.Fatalf("unexpected result: %+v", result)
	}

	if method != http.MethodPost || contentType != "application/json" {
		t.Errorf("got %s with content type %q", method, contentType)
	}

	// An absent or null list would leave mentions enabled.
	if !strings.Contains(string(body), `"allowed_mentions":{"parse":[]}`) {
		t.Error("mentions are not disabled")
	}

	var got webhookRequest
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}

	if len(got.Embeds) != 1 {
		t.Fatalf("got %d embeds, want 1", len(got.Embeds))
	}

	e := got.Embeds[0]
	if e.Author.Name != "forgejo · acme/app" {
		t.Errorf("got author %q, want the event origin", e.Author.Name)
	}

	if e.Title != "[error] Build failed" || e.Color != colorError {
		t.Errorf("got title %q, color %#x", e.Title, e.Color)
	}

	if n := utf8.RuneCountInString(e.Description); n != maxDescriptionLength {
		t.Errorf("description has %d characters, want %d", n, maxDescriptionLength)
	}
}

func TestNotifyReportsHTTPFailure(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()

	result := New(Config{Webhook: srv.URL}).Notify(context.Background(), notifier.Message{})

	if result.Success || result.Error == nil || result.Error.Error() != "channel default: 404 Not Found" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestNotifyErrorDoesNotLeakWebhook(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	closedURL := srv.URL
	srv.Close()

	for _, webhook := range []string{closedURL + "/secret-token", "http://bad host/secret-token"} {
		result := New(Config{Webhook: webhook}).Notify(context.Background(), notifier.Message{})

		if result.Success || result.Error == nil {
			t.Fatalf("expected an error, got %+v", result)
		}

		if strings.Contains(result.Error.Error(), "secret-token") {
			t.Errorf("error leaks the webhook URL: %v", result.Error)
		}
	}
}

func TestTruncate(t *testing.T) {
	for _, tt := range []struct{ in, want string }{
		{"abc", "abc"},
		{"abcd", "abcd"},
		{"éèàùç", "éèà…"},
	} {
		if got := truncate(tt.in, 4); got != tt.want {
			t.Errorf("truncate(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
