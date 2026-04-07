package analytics

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"lp.ag-media.ru/internal/domain"
	"lp.ag-media.ru/internal/repository"
)

// EventBuffer is an in-memory buffer that batches analytics events and
// periodically flushes them to the database via the repository.
type EventBuffer struct {
	mu            sync.Mutex
	events        []domain.AnalyticsEvent
	repo          *repository.AnalyticsRepository
	flushInterval time.Duration
	maxBatch      int
	cancel        context.CancelFunc
	done          chan struct{}
}

// NewEventBuffer creates a new EventBuffer.
func NewEventBuffer(repo *repository.AnalyticsRepository, flushInterval time.Duration, maxBatch int) *EventBuffer {
	return &EventBuffer{
		repo:          repo,
		flushInterval: flushInterval,
		maxBatch:      maxBatch,
		events:        make([]domain.AnalyticsEvent, 0, maxBatch),
	}
}

// Add appends an event to the buffer. If the buffer reaches maxBatch, a flush
// is triggered asynchronously.
func (b *EventBuffer) Add(event domain.AnalyticsEvent) {
	b.mu.Lock()
	b.events = append(b.events, event)
	shouldFlush := len(b.events) >= b.maxBatch
	b.mu.Unlock()

	if shouldFlush {
		go b.flush(context.Background())
	}
}

// Start begins the background flush goroutine that periodically writes
// buffered events to the database.
func (b *EventBuffer) Start(ctx context.Context) {
	ctx, b.cancel = context.WithCancel(ctx)
	b.done = make(chan struct{})

	go b.run(ctx)
}

// Stop cancels the background goroutine and drains any remaining events.
func (b *EventBuffer) Stop() {
	if b.cancel != nil {
		b.cancel()
		<-b.done
	}
}

func (b *EventBuffer) run(ctx context.Context) {
	defer close(b.done)

	ticker := time.NewTicker(b.flushInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			// Drain remaining events before exiting.
			b.flush(context.Background())
			return
		case <-ticker.C:
			b.flush(ctx)
		}
	}
}

// flush swaps the internal buffer under lock and inserts the batch outside
// the lock to minimise contention. Errors are logged and events are dropped
// (acceptable for analytics data).
func (b *EventBuffer) flush(ctx context.Context) {
	b.mu.Lock()
	if len(b.events) == 0 {
		b.mu.Unlock()
		return
	}
	batch := b.events
	b.events = make([]domain.AnalyticsEvent, 0, b.maxBatch)
	b.mu.Unlock()

	if err := b.repo.BatchInsertEvents(ctx, batch); err != nil {
		slog.Error("failed to flush analytics events",
			"count", len(batch),
			"error", err,
		)
	} else {
		slog.Debug("flushed analytics events", "count", len(batch))
	}
}
