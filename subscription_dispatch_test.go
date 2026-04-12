package nostr

import (
	"context"
	"testing"
	"time"
)

// Regression: 549f7af collapsed the stored/live select branches in
// dispatchEvent so live events also raced against <-eoseTimedOut. That
// channel stays closed forever after the EOSE deadline, so post-EOSE
// events were dropped whenever the closed-channel arm won the select.
func TestDispatchEventAfterEOSETimeout(t *testing.T) {
	ctx, cancel := context.WithCancelCause(context.Background())
	t.Cleanup(func() { cancel(nil) })

	sub := &Subscription{
		Events:       make(chan Event, 1),
		Context:      ctx,
		cancel:       cancel,
		eoseTimedOut: make(chan struct{}),
	}
	sub.live.Store(true)
	sub.eosed.Store(true) // post-EOSE: dispatchEvent must take the live path
	close(sub.eoseTimedOut)

	const n = 100
	for i := 0; i < n; i++ {
		sub.dispatchEvent(Event{})
	}

	got := 0
	deadline := time.After(time.Second)
	for got < n {
		select {
		case <-sub.Events:
			got++
		case <-deadline:
			t.Fatalf("received %d/%d live events; rest dropped via closed eoseTimedOut", got, n)
		}
	}
}
