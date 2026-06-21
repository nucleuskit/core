package nucleuscontext

import "context"

type Metadata map[string]string

type metadataKey struct{}

func WithMetadata(ctx context.Context, metadata Metadata) context.Context {
	copied := make(Metadata, len(metadata))
	for key, value := range metadata {
		copied[key] = value
	}
	return context.WithValue(ctx, metadataKey{}, copied)
}

func MetadataFrom(ctx context.Context) Metadata {
	metadata, _ := ctx.Value(metadataKey{}).(Metadata)
	copied := make(Metadata, len(metadata))
	for key, value := range metadata {
		copied[key] = value
	}
	return copied
}
