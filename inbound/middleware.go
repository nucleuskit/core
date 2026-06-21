package inbound

import "context"

type Handler interface {
	Handle(context.Context, Request) (any, error)
}

type HandlerFunc func(context.Context, Request) (any, error)

func (fn HandlerFunc) Handle(ctx context.Context, request Request) (any, error) {
	return fn(ctx, request)
}

type Middleware func(Handler) Handler

func Chain(middleware ...Middleware) Middleware {
	return func(next Handler) Handler {
		for i := len(middleware) - 1; i >= 0; i-- {
			if middleware[i] == nil {
				continue
			}
			next = middleware[i](next)
		}
		return next
	}
}
