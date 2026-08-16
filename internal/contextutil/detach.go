package contextutil

import "context"

func Detach(ctx context.Context) context.Context {
	return context.Background()
}
