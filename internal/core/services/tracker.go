// internal/core/services/tracker.go

package services

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/apcrz/go-rhythm/internal/core/ports"
)

type Tracker struct {
	reader ports.KeyReader
	repo   ports.Repository
	buffer map[ports.KeyEvent]int
	mu     sync.Mutex // Adicionado para evitar Race Condition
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

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return t.flush()

		case event, ok := <-events:
			if !ok {
				return nil
			}
			t.mu.Lock()
			t.buffer[event]++
			t.mu.Unlock()

		case <-ticker.C:
			t.flush()
		}
	}
}

func (t *Tracker) flush() error {
	t.mu.Lock()
	if len(t.buffer) == 0 {
		t.mu.Unlock()
		return nil
	}

	// Snapshot do buffer para liberar o mapa rapidamente
	batch := t.buffer
	t.buffer = make(map[ports.KeyEvent]int)
	t.mu.Unlock()

	fmt.Printf("Salvando batch de %d entradas...\n", len(batch))
	return t.repo.SaveBatch(context.Background(), batch)
}