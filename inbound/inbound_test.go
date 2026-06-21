package inbound

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestRequestExposesWellKnownMetadata(t *testing.T) {
	metadata := Metadata{}
	metadata.Set(KeyTraceID, "trace-1")
	metadata.Set(KeyRequestID, "request-1")
	metadata.Set(KeyTenant, "tenant-1")
	metadata.Add("x-extra", "first")
	metadata.Add("x-extra", "second")

	request := Request{
		Kind: KindHTTP,
		Route: Route{
			Method:    "GET",
			Path:      "/users/{id}",
			Operation: "getUser",
		},
		Body: Body{
			ContentType: "application/json",
			Bytes:       []byte(`{"id":"42"}`),
		},
		Metadata: metadata,
	}

	if request.TraceID() != "trace-1" {
		t.Fatalf("expected trace id trace-1, got %q", request.TraceID())
	}
	if request.RequestID() != "request-1" {
		t.Fatalf("expected request id request-1, got %q", request.RequestID())
	}
	if request.Tenant() != "tenant-1" {
		t.Fatalf("expected tenant tenant-1, got %q", request.Tenant())
	}
	if got := request.Metadata.Values("x-extra"); !reflect.DeepEqual(got, []string{"first", "second"}) {
		t.Fatalf("unexpected x-extra values: %#v", got)
	}
	if request.TransportKind() != KindHTTP {
		t.Fatalf("expected HTTP transport kind, got %q", request.TransportKind())
	}
	if request.Endpoint() != "/users/{id}" {
		t.Fatalf("expected endpoint from route path, got %q", request.Endpoint())
	}
	if request.Operation() != "getUser" {
		t.Fatalf("expected operation getUser, got %q", request.Operation())
	}
	if got := request.HeaderCarrier().Get("x-extra"); got != "first" {
		t.Fatalf("expected header carrier to expose x-extra, got %q", got)
	}
	metadataCarrier := request.MetadataCarrier()
	if got := metadataCarrier.Get(KeyTenant); got != "tenant-1" {
		t.Fatalf("expected metadata carrier to expose tenant, got %q", got)
	}
	if cloned, ok := metadataCarrier.(Metadata); ok {
		cloned.Set(KeyTenant, "mutated")
	}
	if request.Tenant() != "tenant-1" {
		t.Fatalf("metadata carrier mutated request metadata: %#v", request.Metadata)
	}
}

func TestRequestOperationFallsBackToStableRouteSelector(t *testing.T) {
	request := Request{
		Kind: KindHTTP,
		Route: Route{
			Method: "POST",
			Path:   "/users",
		},
	}

	if request.Operation() != "POST /users" {
		t.Fatalf("expected method path operation fallback, got %q", request.Operation())
	}

	request.Route = Route{
		Method: "/nucleus.UserService/GetUser",
		Path:   "/nucleus.UserService/GetUser",
	}
	if request.Operation() != "/nucleus.UserService/GetUser" {
		t.Fatalf("expected full method operation fallback, got %q", request.Operation())
	}
}

func TestMetadataFromNilCarrierReturnsEmptyMetadata(t *testing.T) {
	metadata := MetadataFromCarrier(nil)

	if metadata.Get(KeyTraceID) != "" || len(metadata) != 0 {
		t.Fatalf("expected empty metadata from nil carrier, got %#v", metadata)
	}
}

func TestMetadataCloneDoesNotShareSlices(t *testing.T) {
	metadata := Metadata{}
	metadata.Add("x-extra", "first")

	cloned := metadata.Clone()
	cloned.Add("x-extra", "second")

	if got := metadata.Values("x-extra"); !reflect.DeepEqual(got, []string{"first"}) {
		t.Fatalf("original metadata was mutated: %#v", got)
	}
}

func TestMiddlewareChainWrapsHandlerInOrder(t *testing.T) {
	var calls []string
	first := func(next Handler) Handler {
		return HandlerFunc(func(ctx context.Context, request Request) (any, error) {
			calls = append(calls, "first-before")
			response, err := next.Handle(ctx, request)
			calls = append(calls, "first-after")
			return response, err
		})
	}
	second := func(next Handler) Handler {
		return HandlerFunc(func(ctx context.Context, request Request) (any, error) {
			calls = append(calls, "second-before")
			response, err := next.Handle(ctx, request)
			calls = append(calls, "second-after")
			return response, err
		})
	}

	handler := Chain(first, second)(HandlerFunc(func(context.Context, Request) (any, error) {
		calls = append(calls, "handler")
		return "ok", nil
	}))

	response, err := handler.Handle(context.Background(), Request{Kind: KindWorker})
	if err != nil {
		t.Fatal(err)
	}
	if response != "ok" {
		t.Fatalf("unexpected response: %#v", response)
	}
	want := []string{"first-before", "second-before", "handler", "second-after", "first-after"}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("unexpected calls: %#v", calls)
	}
}

func TestHandlerFuncCanReturnError(t *testing.T) {
	handlerErr := errors.New("handler failed")
	handler := HandlerFunc(func(context.Context, Request) (any, error) {
		return nil, handlerErr
	})

	_, err := handler.Handle(context.Background(), Request{Kind: KindGRPC})
	if !errors.Is(err, handlerErr) {
		t.Fatalf("expected handler error, got %v", err)
	}
}
