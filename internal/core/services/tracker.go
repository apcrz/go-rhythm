// internal/core/services/tracker.go

package services

import (
	"context"
	"fmt"
	"time"

	"github.com/apcrz/go-rhythm/internal/core/ports"
)

type Tracker struct {
	reader ports.KeyReader
	repo   ports.Repository
	buffer map[string]int
}

func NewTracker(r ports.KeyReader, db ports.Repository) *Tracker {
	return &Tracker{
		reader: r,
		repo:   db,
		buffer: make(map[string]int),
	}
}

func (t *Tracker) Start(ctx context.Context) error {
	fmt.Println("--> Serviço iniciado. Aguardando teclas...")

	events, err := t.reader.Stream(ctx)
	if err != nil {
		return err
	}

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return t.flush(context.Background())

		case key, ok := <-events:
			if !ok {
				return nil
			}
			t.buffer[key]++

		case <-ticker.C:
			if len(t.buffer) > 0 {
				go t.flush(context.Background())
			}
		}
	}
}

func (t *Tracker) flush(ctx context.Context) error {
	batch := make(map[string]int)
	for k, v := range t.buffer {
		batch[k] = v
	}
	t.buffer = make(map[string]int)

	fmt.Printf("Salvando batch: %d teclas únicas...\n", len(batch))
	return t.repo.SaveBatch(ctx, batch)
}