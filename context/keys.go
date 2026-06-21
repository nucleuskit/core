package nucleuscontext

import "context"

type key string

const (
	traceIDKey   key = "trace_id"
	requestIDKey key = "request_id"
	tenantKey    key = "tenant"
)

func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDKey, traceID)
}

func TraceID(ctx context.Context) string {
	value, _ := ctx.Value(traceIDKey).(string)
	return value
}

func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

func RequestID(ctx context.Context) string {
	value, _ := ctx.Value(requestIDKey).(string)
	return value
}

func WithTenant(ctx context.Context, tenant string) context.Context {
	return context.WithValue(ctx, tenantKey, tenant)
}

func Tenant(ctx context.Context) string {
	value, _ := ctx.Value(tenantKey).(string)
	return value
}
