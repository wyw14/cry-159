package campaign

import "context"

func RuntimeContext(request context.Context) (context.Context, context.CancelFunc) {
	base := context.WithoutCancel(request)
	return context.WithCancel(base)
}
