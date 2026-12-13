package conveyer

import (
	"context"
	"errors"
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
	function func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	in := c.getOrCreateChan(input)
	outs := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outs = append(outs, c.getOrCreateChan(name))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {

		return function(ctx, in, outs)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	function func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	ins := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		ins = append(ins, c.getOrCreateChan(name))
	}
	out := c.getOrCreateChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {

		return function(ctx, ins, out)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		wg        sync.WaitGroup
		once      sync.Once
		errResult error
	)

	for _, hand := range c.handlers {
		wg.Add(1)
		go func(h handler) {
			defer wg.Done()

			if err := h(ctx); err != nil {
				once.Do(func() {
					errResult = err
					cancel()
				})
			}
		}(hand)
	}

	wg.Wait()
	c.mu.Lock()
	for _, ch := range c.channels {
		close(ch)
	}
	c.mu.Unlock()

	return errResult
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()

	ch, ok := c.channels[input]
	c.mu.RUnlock()

	if !ok {

		return errors.New(errChanNotFound)
	}

	ch <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	ch, ok := c.channels[output]
	c.mu.RUnlock()

	if !ok {

		return "", errors.New(errChanNotFound)
	}

	data, ok := <-ch
	if !ok {

		return undefined, nil
	}

	return data, nil
}
