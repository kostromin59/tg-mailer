package events_test

import (
	"context"
	"testing"
	"time"

	"tg-mailer/internal/events"
)

// Event mock
type testEvent struct {
	ID int
}

func (*testEvent) Event() string {
	return "testEvent"
}

var _ events.Event = (*testEvent)(nil)

// Handler mock
type testHandler struct {
	ch chan events.Event
}

func (th *testHandler) Handle(ctx context.Context, e events.Event) {
	th.ch <- e
}

var _ events.Handler = (*testHandler)(nil)

func TestLocalDispatcher(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	firstHandler := &testHandler{
		ch: make(chan events.Event),
	}

	secondHandler := &testHandler{
		ch: make(chan events.Event),
	}
	ld := events.NewLocalDispatcher(ctx)
	ld.Start(firstHandler, secondHandler)

	t.Run("handle first event", func(t *testing.T) {
		ld.Dispatch(&testEvent{
			ID: 5,
		})

		select {
		case <-time.After(100 * time.Millisecond):
			t.Errorf("the first handler didn't handled event")
		case e := <-firstHandler.ch:
			ev, ok := e.(*testEvent)
			if !ok {
				t.Error("got invalid event")
			}

			if ev.ID != 5 {
				t.Errorf("expected event id %d got %d in the first handler", 5, ev.ID)
			}
		}

		select {
		case <-time.After(100 * time.Millisecond):
			t.Errorf("the second handler didn't handled event")
		case e := <-secondHandler.ch:
			ev, ok := e.(*testEvent)
			if !ok {
				t.Error("got invalid event")
			}

			if ev.ID != 5 {
				t.Errorf("expected event id %d got %d in the second handler", 5, ev.ID)
			}
		}
	})

	t.Run("handle second event", func(t *testing.T) {
		ld.Dispatch(&testEvent{
			ID: 15,
		})

		select {
		case <-time.After(100 * time.Millisecond):
			t.Errorf("the first handler didn't handled event")
		case e := <-firstHandler.ch:
			ev, ok := e.(*testEvent)
			if !ok {
				t.Error("got invalid event")
			}

			if ev.ID != 15 {
				t.Errorf("expected event id %d got %d in the first handler", 15, ev.ID)
			}
		}

		select {
		case <-time.After(100 * time.Millisecond):
			t.Errorf("the second handler didn't handled event")
		case e := <-secondHandler.ch:
			ev, ok := e.(*testEvent)
			if !ok {
				t.Error("got invalid event")
			}

			if ev.ID != 15 {
				t.Errorf("expected event id %d got %d in the second handler", 15, ev.ID)
			}
		}
	})

	t.Run("skip handling when context is canceled", func(t *testing.T) {
		cancel()

		ld.Dispatch(&testEvent{
			ID: -1,
		})

		ld.Wait()

		select {
		case <-time.After(100 * time.Millisecond):
		case <-firstHandler.ch:
			t.Errorf("the first handler got event after canceling context")
		}

		select {
		case <-time.After(100 * time.Millisecond):
		case <-secondHandler.ch:
			t.Errorf("the second handler got event after canceling context")
		}
	})
}
