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
    GetRange(ctx context.Context, from int64, to int64) ([]KeyRecord, error)
	Close() error
}

type KeyRecord struct {
	Key       string `json:"key"`
	Device    string `json:"device"`
	Count     int    `json:"count"`
	Timestamp int64  `json:"timestamp"`
}
