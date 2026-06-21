package inbound

import "strings"

type Kind string

const (
	KindHTTP   Kind = "http"
	KindGRPC   Kind = "grpc"
	KindWorker Kind = "worker"
)

const (
	KeyTraceID   = "trace_id"
	KeyRequestID = "request_id"
	KeyTenant    = "tenant"

	HeaderTraceParent = "traceparent"
	HeaderRequestID   = "x-request-id"
	HeaderTenant      = "x-tenant-id"
)

type Route struct {
	Method    string
	Path      string
	Operation string
}

type Body struct {
	ContentType string
	Bytes       []byte
	Value       any
}

type Request struct {
	Kind     Kind
	Route    Route
	Body     Body
	Metadata Metadata
}

func (r Request) TransportKind() Kind {
	return r.Kind
}

func (r Request) Endpoint() string {
	if r.Route.Path != "" {
		return r.Route.Path
	}
	return r.Route.Method
}

func (r Request) Operation() string {
	if r.Route.Operation != "" {
		return r.Route.Operation
	}
	endpoint := r.Endpoint()
	if r.Route.Method == "" || r.Route.Method == endpoint {
		return endpoint
	}
	return r.Route.Method + " " + endpoint
}

func (r Request) HeaderCarrier() Carrier {
	return r.Metadata.Clone()
}

func (r Request) MetadataCarrier() Carrier {
	return r.Metadata.Clone()
}

func (r Request) TraceID() string {
	return r.Metadata.Get(KeyTraceID)
}

func (r Request) RequestID() string {
	return r.Metadata.Get(KeyRequestID)
}

func (r Request) Tenant() string {
	return r.Metadata.Get(KeyTenant)
}

type Carrier interface {
	Get(key string) string
	Values(key string) []string
}

type Metadata map[string][]string

func (m Metadata) Add(key string, value string) {
	key = normalizeKey(key)
	if key == "" {
		return
	}
	m[key] = append(m[key], value)
}

func (m Metadata) Set(key string, value string) {
	key = normalizeKey(key)
	if key == "" {
		return
	}
	m[key] = []string{value}
}

func (m Metadata) Get(key string) string {
	values := m.Values(key)
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func (m Metadata) Values(key string) []string {
	values := m[normalizeKey(key)]
	copied := make([]string, len(values))
	copy(copied, values)
	return copied
}

func (m Metadata) Clone() Metadata {
	copied := make(Metadata, len(m))
	for key, values := range m {
		copied[key] = append([]string(nil), values...)
	}
	return copied
}

func MetadataFromCarrier(carrier Carrier) Metadata {
	metadata := Metadata{}
	if carrier == nil {
		return metadata
	}
	setFromCarrier(metadata, KeyTraceID, carrier, HeaderTraceParent)
	setFromCarrier(metadata, KeyRequestID, carrier, HeaderRequestID)
	setFromCarrier(metadata, KeyTenant, carrier, HeaderTenant)
	return metadata
}

func setFromCarrier(metadata Metadata, metadataKey string, carrier Carrier, carrierKey string) {
	for _, value := range carrier.Values(carrierKey) {
		metadata.Add(carrierKey, value)
	}
	if value := carrier.Get(carrierKey); value != "" {
		metadata.Set(metadataKey, value)
	}
}

func normalizeKey(key string) string {
	return strings.ToLower(strings.TrimSpace(key))
}
