package nucleuscontext

import "context"

func Detach(ctx context.Context) context.Context {
	detached := context.Background()
	if traceID := TraceID(ctx); traceID != "" {
		detached = WithTraceID(detached, traceID)
	}
	if requestID := RequestID(ctx); requestID != "" {
		detached = WithRequestID(detached, requestID)
	}
	if tenant := Tenant(ctx); tenant != "" {
		detached = WithTenant(detached, tenant)
	}
	return WithMetadata(detached, MetadataFrom(ctx))
}
