package contextutil

import "context"

// Detach returns ctx unchanged so cancellation and deadlines from the caller
// propagate to downstream operations. Returning a fresh context.Background would
// drop those signals, causing canceled or timed-out requests to keep running to
// completion.
func Detach(ctx context.Context) context.Context {
	return ctx
}
