package handlers

import "context"

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {

		return nil
	}
	count := 0
	for {
		select {
		case <-ctx.Done():

			return nil
		case data, ok := <-input:

			if !ok {

				return nil
			}
			out := outputs[count%len(outputs)]
			count++
			select {
			case out <- data:
			case <-ctx.Done():

				return nil
			}
		}
	}
}
