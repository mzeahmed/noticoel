package dispatcher

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/mzeahmed/noticoel/internal/notifier"
)

type fakeNotifier struct {
	name   string
	notify func(ctx context.Context) error
}

func (f fakeNotifier) Name() string { return f.name }

func (f fakeNotifier) Notify(ctx context.Context, _ notifier.Message) notifier.Result {
	err := f.notify(ctx)

	return notifier.Result{Notifier: f.name, Success: err == nil, Error: err}
}

func TestDispatchIsConcurrentAndBounded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sleep := func(context.Context) error {
			time.Sleep(5 * time.Second)
			return nil
		}
		hang := func(ctx context.Context) error {
			<-ctx.Done()
			return ctx.Err()
		}

		d := New("")
		d.Register(fakeNotifier{"slow-1", sleep})
		d.Register(fakeNotifier{"hanging", hang})
		d.Register(fakeNotifier{"slow-2", sleep})

		start := time.Now()
		results := d.Dispatch(context.Background(), notifier.Message{})

		if elapsed := time.Since(start); elapsed != notifyTimeout {
			t.Errorf("dispatch took %s, want %s", elapsed, notifyTimeout)
		}

		for i, want := range []struct {
			name    string
			success bool
		}{{"slow-1", true}, {"hanging", false}, {"slow-2", true}} {
			if results[i].Notifier != want.name || results[i].Success != want.success {
				t.Errorf("result %d = %+v, want %+v", i, results[i], want)
			}
		}
	})
}

func TestDispatchRecoversFromPanic(t *testing.T) {
	d := New("")
	d.Register(fakeNotifier{"broken", func(context.Context) error { panic("boom") }})
	d.Register(fakeNotifier{"ok", func(context.Context) error { return nil }})

	results := d.Dispatch(context.Background(), notifier.Message{})

	if results[0].Success || results[0].Error == nil || results[0].Notifier != "broken" {
		t.Errorf("unexpected result for the panicking notifier: %+v", results[0])
	}

	if !results[1].Success {
		t.Errorf("the other notifier should succeed: %+v", results[1])
	}
}

type recordingNotifier struct{ got notifier.Message }

func (r *recordingNotifier) Name() string { return "recording" }

func (r *recordingNotifier) Notify(_ context.Context, msg notifier.Message) notifier.Result {
	r.got = msg

	return notifier.Result{Success: true}
}

func TestDispatchAddsInstance(t *testing.T) {
	n := &recordingNotifier{}
	d := New("local")
	d.Register(n)
	d.Dispatch(context.Background(), notifier.Message{Source: "forgejo"})

	if n.got.Instance != "local" || n.got.Source != "forgejo" {
		t.Errorf("unexpected message: %+v", n.got)
	}
}
