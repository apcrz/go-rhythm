package ports

import "context"

type KeyEvent struct {
	Key    string
	Device string
}

type KeyReader interface {
	Stream(ctx context.Context) (<-chan KeyEvent, error)
}

type Repository interface {
	SaveBatch(ctx context.Context, batch map[KeyEvent]int) error
	GetUnsynced(ctx context.Context, limit int) ([]KeyRecord, error)
	MarkAsSynced(ctx context.Context, ids []int64) error

	Close() error
}

type KeyRecord struct {
	ID        int64  `json:"-"`
	Key       string `json:"key_name"`
	Device    string `json:"device_name"`
	Count     int    `json:"count"`
	Timestamp int64  `json:"timestamp"`
}