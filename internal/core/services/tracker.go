package services

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/apcrz/go-rhythm/internal/core/ports"
)

type Tracker struct {
	reader ports.KeyReader
	repo   ports.Repository
	buffer map[ports.KeyEvent]int
	mu     sync.Mutex
}

func NewTracker(r ports.KeyReader, db ports.Repository) *Tracker {
	return &Tracker{
		reader: r,
		repo:   db,
		buffer: make(map[ports.KeyEvent]int),
	}
}

func (t *Tracker) Start(ctx context.Context) error {
	events, err := t.reader.Stream(ctx)
	if err != nil {
		return err
	}

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return t.flush(ctx)

		case event, ok := <-events:
			if !ok {
				return t.flush(ctx)
			}

			event.Key = "activity_pulse" 

			t.mu.Lock()
			t.buffer[event]++
			t.mu.Unlock()

		case <-ticker.C:
			if err := t.flush(ctx); err != nil {
				log.Printf("[WARN] erro no flush local: %v", err)
			}
		}
	}
}

func (t *Tracker) flush(ctx context.Context) error {
	t.mu.Lock()
	if len(t.buffer) == 0 {
		t.mu.Unlock()
		return nil
	}

	batch := t.buffer
	t.buffer = make(map[ports.KeyEvent]int)
	t.mu.Unlock()

	return t.repo.SaveBatch(ctx, batch)
}