package events

import (
	"context"
	"sync"
)

//go:generate go tool mockgen -destination ../tests/mocks/mock_event_dispatcher.go -package mocks . Dispatcher
type Dispatcher interface {
	Dispatch(e Event)
}

//go:generate go tool mockgen -destination ../tests/mocks/mock_event_handler.go -package mocks . Handler
type Handler interface {
	Handle(ctx context.Context, e Event)
}

var _ Dispatcher = (*LocalDispatcher)(nil)

type LocalDispatcher struct {
	ctx      context.Context
	handlers []Handler
	ch       chan Event
	wg       sync.WaitGroup
}

func NewLocalDispatcher(ctx context.Context) *LocalDispatcher {
	ld := &LocalDispatcher{
		ctx: ctx,
	}

	return ld
}

func (ld *LocalDispatcher) Start(handlers ...Handler) {
	ld.handlers = handlers
	ld.ch = make(chan Event, len(handlers))

	go ld.run()
}

func (ld *LocalDispatcher) run() {
	defer close(ld.ch)

	for {
		select {
		case <-ld.ctx.Done():
			return
		case e, ok := <-ld.ch:
			if !ok {
				return
			}

			for _, h := range ld.handlers {
				ld.wg.Go(func() {
					h.Handle(ld.ctx, e)
				})
			}
		}
	}
}

func (ld *LocalDispatcher) Dispatch(e Event) {
	if ld.ctx.Err() != nil {
		return
	}

	go func() {
		select {
		case ld.ch <- e:
			return

		case <-ld.ctx.Done():
			return
		}
	}()
}

func (ld *LocalDispatcher) Wait() {
	ld.wg.Wait()
}
