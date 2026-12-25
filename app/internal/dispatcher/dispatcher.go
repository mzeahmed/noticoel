package dispatcher

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/mzeahmed/noticoel/internal/notifier"
)

// notifyTimeout bounds each delivery. Dispatch runs within the HTTP
// request that published the event, so it must stay below the server's
// WriteTimeout (10s) for the producer to still get its response.
const notifyTimeout = 8 * time.Second

type Dispatcher struct {
	instance  string
	notifiers []notifier.Notifier
}

// New creates a Dispatcher. instance is the name of this Noticoel server,
// added to every message; it may be empty.
func New(instance string) *Dispatcher {
	return &Dispatcher{instance: instance}
}

func (d *Dispatcher) Register(n notifier.Notifier) {
	d.notifiers = append(d.notifiers, n)
}

// Validate returns the first objection a registered notifier has to msg.
func (d *Dispatcher) Validate(msg notifier.Message) error {
	for _, n := range d.notifiers {
		if v, ok := n.(notifier.Validator); ok {
			if err := v.Validate(msg); err != nil {
				return err
			}
		}
	}

	return nil
}

// Dispatch sends msg to every registered notifier concurrently, so a slow
// channel doesn't delay the others, and waits for all of them. Results
// are in registration order.
func (d *Dispatcher) Dispatch(ctx context.Context, msg notifier.Message) []notifier.Result {
	msg.Instance = d.instance

	ctx, cancel := context.WithTimeout(ctx, notifyTimeout)
	defer cancel()

	results := make([]notifier.Result, len(d.notifiers))

	var wg sync.WaitGroup
	for i, n := range d.notifiers {
		wg.Go(func() {
			results[i] = notify(ctx, n, msg)
		})
	}
	wg.Wait()

	return results
}

// notify calls n, turning a panic into a failed Result: the HTTP recovery
// middleware doesn't cover goroutines, so it would crash the process.
func notify(ctx context.Context, n notifier.Notifier, msg notifier.Message) (result notifier.Result) {
	defer func() {
		if r := recover(); r != nil {
			result = notifier.Result{
				Notifier: n.Name(),
				Error:    fmt.Errorf("panic: %v", r),
				SentAt:   time.Now(),
			}
		}
	}()

	return n.Notify(ctx, msg)
}
