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

func (c *Conveyer) RegisterDecorator(
	function func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	in := c.getOrCreateChan(input)
	out := c.getOrCreateChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {

		return function(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	in := c.getOrCreateChan(input)
	outs := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outs = append(outs, c.getOrCreateChan(name))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {

		return fn(ctx, in, outs)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	ins := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		ins = append(ins, c.getOrCreateChan(name))
	}
	out := c.getOrCreateChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {

		return fn(ctx, ins, out)
	})
}
