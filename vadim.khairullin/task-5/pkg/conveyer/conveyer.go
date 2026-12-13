package conveyer

import (
	"context"
	"sync"
)

const (
	errChanNotFound = "chan not found"
	undefined       = "undefined"
)

type handler func(ctx context.Context) error
type Conveyer struct {
	size     int
	mu       sync.RWMutex
	channels map[string]chan string
	handlers []handler
}

func (c *Conveyer) getOrCreateChan(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	ch, ok := c.channels[name]
	if !ok {
		ch = make(chan string, c.size)
		c.channels[name] = ch
	}
	return ch
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
	}
}
