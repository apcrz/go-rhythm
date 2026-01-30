// internal/core/ports/ports.go

package ports

import "context"

type KeyReader interface {
	Stream(ctx context.Context) (<-chan string, error)
}

type Repository interface {
	SaveBatch(ctx context.Context, batch map[string]int) error
	Close() error
}