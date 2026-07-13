package tdclient

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"tg-mailer/internal/events"
	"tg-mailer/internal/models"
)

type ReplyRepository interface {
	FindRandomByChannelCategoryID(ctx context.Context, id int64) (models.Reply, error)
}

type QueueItem struct {
	Event       *events.NotifyDTO
	Reply       models.Reply
	AccountID   string
	Attempts    int
	NextRetryAt time.Time
}

type EventsHandler struct {
	replyRepo   ReplyRepository
	accountPool *Pool

	queue        []*QueueItem
	queueMu      sync.Mutex
	isProcessing bool

	accountTimeouts map[string]time.Time
	accountMu       sync.Mutex

	lastMessageTime time.Time
	messageDelay    time.Duration
	messageMu       sync.Mutex

	processTicker *time.Ticker
	stopChan      chan struct{}
}

func NewEventsHandler(
	replyRepo ReplyRepository,
	accountPool *Pool,
) *EventsHandler {
	handler := &EventsHandler{
		replyRepo:       replyRepo,
		accountPool:     accountPool,
		queue:           make([]*QueueItem, 0),
		accountTimeouts: make(map[string]time.Time),
		messageDelay:    5 * time.Second,
		stopChan:        make(chan struct{}),
	}

	handler.processTicker = time.NewTicker(1 * time.Second)
	go handler.processQueue()

	return handler
}

func (eh *EventsHandler) Close() {
	close(eh.stopChan)
	eh.processTicker.Stop()
}

func (eh *EventsHandler) Handle(ctx context.Context, e events.Event) {
	const op = "tdclient.EventsHandler.Handle"
	log := slog.With(
		slog.String("op", op),
		slog.String("e", e.Event()),
	)

	switch dto := e.(type) {
	case *events.NotifyDTO:
		_, ok := eh.accountPool.TakeByID(dto.AccountID)
		if !ok {
			log.Error("cannot take account", slog.String("accountID", dto.AccountID))
			return
		}

		reply, err := eh.replyRepo.FindRandomByChannelCategoryID(ctx, dto.ChannelCategoryID)
		if err != nil {
			slog.Error("find random reply by channel category id error", slog.String("err", err.Error()))
			return
		}

		eh.addToQueue(dto, reply, dto.AccountID)

		slog.Info("message added to queue",
			slog.Int64("channelID", dto.MessageChannelID),
			slog.String("accountID", dto.AccountID),
		)
	}
}

func (eh *EventsHandler) addToQueue(dto *events.NotifyDTO, reply models.Reply, accountID string) {
	eh.queueMu.Lock()
	defer eh.queueMu.Unlock()

	item := &QueueItem{
		Event:       dto,
		Reply:       reply,
		AccountID:   accountID,
		Attempts:    0,
		NextRetryAt: time.Now(),
	}

	eh.queue = append(eh.queue, item)
	slog.Debug("added to queue", slog.Int("queue_size", len(eh.queue)))
}

func (eh *EventsHandler) processQueue() {
	for {
		select {
		case <-eh.processTicker.C:
			eh.tryProcessNext()
		case <-eh.stopChan:
			return
		}
	}
}

func (eh *EventsHandler) tryProcessNext() {
	eh.queueMu.Lock()
	defer eh.queueMu.Unlock()

	if len(eh.queue) == 0 || eh.isProcessing {
		return
	}

	if !eh.canSendMessage() {
		return
	}

	item := eh.queue[0]

	if time.Now().Before(item.NextRetryAt) {
		return
	}

	if !eh.canProcessAccount(item.AccountID) {
		return
	}

	eh.isProcessing = true
	go eh.processItem(item)
}

func (eh *EventsHandler) canSendMessage() bool {
	eh.messageMu.Lock()
	defer eh.messageMu.Unlock()

	return time.Since(eh.lastMessageTime) >= eh.messageDelay
}

func (eh *EventsHandler) updateMessageTime() {
	eh.messageMu.Lock()
	defer eh.messageMu.Unlock()
	eh.lastMessageTime = time.Now()
}

func (eh *EventsHandler) canProcessAccount(accountID string) bool {
	eh.accountMu.Lock()
	defer eh.accountMu.Unlock()

	timeout, exists := eh.accountTimeouts[accountID]
	if !exists {
		return true
	}

	return time.Now().After(timeout)
}

func (eh *EventsHandler) setAccountTimeout(accountID string, duration time.Duration) {
	eh.accountMu.Lock()
	defer eh.accountMu.Unlock()
	eh.accountTimeouts[accountID] = time.Now().Add(duration)
}

func (eh *EventsHandler) clearAccountTimeout(accountID string) {
	eh.accountMu.Lock()
	defer eh.accountMu.Unlock()
	delete(eh.accountTimeouts, accountID)
}

func (eh *EventsHandler) processItem(item *QueueItem) {
	defer func() {
		eh.queueMu.Lock()
		eh.isProcessing = false
		eh.queueMu.Unlock()
	}()

	account, ok := eh.accountPool.TakeByID(item.AccountID)
	if !ok {
		slog.Error("cannot take account from pool", slog.String("accountID", item.AccountID))
		eh.retryOrRemove(item, "account not available")
		return
	}

	err := account.Reply(item.Event.MessageChannelID, item.Event.MessageID, item.Event.ThreadID, item.Reply.Value)
	if err != nil {
		slog.Error("reply error",
			slog.String("err", err.Error()),
			slog.Int("attempt", item.Attempts+1),
			slog.String("accountID", item.AccountID),
		)
		eh.retryOrRemove(item, err.Error())
		return
	}

	eh.updateMessageTime()
	eh.clearAccountTimeout(item.AccountID)
	eh.removeFromQueue(item)

	slog.Info("message sent successfully",
		slog.Int64("channelID", item.Event.MessageChannelID),
		slog.Int("attempts", item.Attempts+1),
		slog.String("accountID", item.AccountID),
	)
}

func (eh *EventsHandler) retryOrRemove(item *QueueItem, errorMsg string) {
	item.Attempts++

	if item.Attempts >= 5 {
		slog.Error("max attempts reached, removing from queue",
			slog.Int64("channelID", item.Event.MessageChannelID),
			slog.String("error", errorMsg),
			slog.String("accountID", item.AccountID),
		)
		eh.clearAccountTimeout(item.AccountID)
		eh.removeFromQueue(item)
		return
	}

	retryDelay := time.Duration(1<<uint(item.Attempts)) * 5 * time.Second
	item.NextRetryAt = time.Now().Add(retryDelay)

	eh.setAccountTimeout(item.AccountID, retryDelay)

	slog.Info("scheduled retry",
		slog.Int64("channelID", item.Event.MessageChannelID),
		slog.Int("attempt", item.Attempts),
		slog.Duration("delay", retryDelay),
		slog.String("accountID", item.AccountID),
	)
}

func (eh *EventsHandler) removeFromQueue(item *QueueItem) {
	eh.queueMu.Lock()
	defer eh.queueMu.Unlock()

	if len(eh.queue) == 0 {
		return
	}

	if eh.queue[0] == item {
		eh.queue = eh.queue[1:]
	} else {
		for i, qItem := range eh.queue {
			if qItem == item {
				eh.queue = append(eh.queue[:i], eh.queue[i+1:]...)
				break
			}
		}
	}
}
