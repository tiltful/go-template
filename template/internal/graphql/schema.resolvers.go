package graph

import (
	"context"
	"fmt"
	"time"
)

type queryResolver struct{ *Resolver }

func (r *queryResolver) Hello(ctx context.Context) (string, error) {
	return "hello, world", nil
}

type subscriptionResolver struct{ *Resolver }

func (r *subscriptionResolver) Heartbeat(ctx context.Context) (<-chan string, error) {
	events := make(chan string)
	go func() {
		defer close(events)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case tick := <-ticker.C:
				select {
				case events <- fmt.Sprintf("heartbeat %s", tick.UTC().Format(time.RFC3339)):
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return events, nil
}
