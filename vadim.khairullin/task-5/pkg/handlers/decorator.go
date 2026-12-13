package handlers

import (
	"context"
	"errors"
	"strings"
)

const decPrefix = "decaorated: "

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():

			return nil
		case data, ok := <-input:
			if !ok {

				return nil
			}

			if strings.Contains(data, "no decorator") {

				return errors.New("can't be decorated")
			}

			if !strings.HasPrefix(data, decPrefix) {
				data = decPrefix + data
			}
			select {
			case output <- data:
			case <-ctx.Done():

				return nil
			}
		}
	}
}
