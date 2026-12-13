package conveyer

import (
	"context"
	"sync"
)

type handler func(ctx context.Context) error
type Conveyer struct {
	size     int
	mu       sync.RWMutex
	channels map[string]chan string
	handlers []handler
}
