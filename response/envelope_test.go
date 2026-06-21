package response

import (
	"encoding/json"
	"strings"
	"testing"
)

type codedErr struct{}

func (codedErr) Error() string {
	return "bad input"
}

func (codedErr) ResponseCode() int {
	return 2
}

func (codedErr) ResponseMessage() string {
	return "bad input"
}

func TestEnvelopeFromCodeError(t *testing.T) {
	envelope := Error(codedErr{}, "trace-1")

	if envelope.Code != 2 {
		t.Fatalf("expected code %d, got %d", 2, envelope.Code)
	}
	if envelope.Message != "bad input" {
		t.Fatalf("expected message %q, got %q", "bad input", envelope.Message)
	}
	if envelope.TraceID != "trace-1" {
		t.Fatalf("expected trace id to be preserved")
	}
}

type codedErrWithMetadata struct{}

func (codedErrWithMetadata) Error() string {
	return "validation failed"
}

func (codedErrWithMetadata) ResponseCode() int {
	return 2
}

func (codedErrWithMetadata) ResponseMessage() string {
	return "validation failed"
}

func (codedErrWithMetadata) Reason() string {
	return "VALIDATION_FAILED"
}

func (codedErrWithMetadata) Metadata() map[string]string {
	return map[string]string{"field": "name"}
}

func TestEnvelopeJSONDoesNotExposeReasonOrMetadata(t *testing.T) {
	payload, err := json.Marshal(Error(codedErrWithMetadata{}, "trace-1"))
	if err != nil {
		t.Fatal(err)
	}

	body := string(payload)
	if strings.Contains(body, "metadata") || strings.Contains(body, "reason") || strings.Contains(body, "VALIDATION_FAILED") || strings.Contains(body, "field") {
		t.Fatalf("envelope leaked error internals: %s", body)
	}
	if body != `{"code":2,"message":"validation failed","trace_id":"trace-1"}` {
		t.Fatalf("unexpected envelope json: %s", body)
	}
}
