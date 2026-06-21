package errors

import (
	stderrors "errors"
	"net/http"
	"testing"
)

type generatedCode int

func TestWrapHelpersPreserveCodeAndCause(t *testing.T) {
	cause := stderrors.New("invalid json")
	err := Wrapf(CodeInvalidArgument, cause, "decode %s", "body")

	if err.Code != CodeInvalidArgument {
		t.Fatalf("expected invalid argument code, got %v", err.Code)
	}
	if !stderrors.Is(err, cause) {
		t.Fatalf("expected wrapped cause, got %v", err)
	}
	if !Is(err, CodeInvalidArgument) {
		t.Fatalf("expected helper to match invalid argument")
	}
	if !stderrors.Is(err, New(CodeInvalidArgument, "")) {
		t.Fatalf("expected errors.Is to match by code")
	}
}

func TestCodeErrorReasonAndMetadataAreChainableAndCopied(t *testing.T) {
	input := map[string]string{
		"field":  "name",
		"source": "body",
	}
	err := New(CodeInvalidArgument, "").
		WithReason("VALIDATION_FAILED").
		WithMetadata("field", "username").
		WithMetadataMap(input)
	input["source"] = "query"

	if err.Reason() != "VALIDATION_FAILED" {
		t.Fatalf("expected reason, got %q", err.Reason())
	}
	if err.MetadataValue("field") != "name" {
		t.Fatalf("expected metadata map to override previous field value, got %q", err.MetadataValue("field"))
	}
	if err.MetadataValue("source") != "body" {
		t.Fatalf("expected metadata to be copied from input, got %q", err.MetadataValue("source"))
	}

	got := err.Metadata()
	got["source"] = "mutated"
	if err.MetadataValue("source") != "body" {
		t.Fatalf("metadata accessor exposed mutable internal map: %#v", err.Metadata())
	}
}

func TestHTTPStatusHelpersMapErrorsAndStatuses(t *testing.T) {
	if got := HTTPStatusOf(New(CodePermissionDenied, "")); got != http.StatusForbidden {
		t.Fatalf("expected forbidden status, got %d", got)
	}
	if got := CodeFromHTTPStatus(http.StatusTooManyRequests); got != CodeUnavailable {
		t.Fatalf("expected unavailable for 429, got %v", got)
	}
	if got := CodeFromHTTPStatus(499); got != CodeInvalidArgument {
		t.Fatalf("expected invalid argument for unknown 4xx, got %v", got)
	}
}

func TestCatalogSupportsCoreAndGeneratedCodeLookup(t *testing.T) {
	definition, ok := LookupCode(CodeUnauthenticated.Int())
	if !ok {
		t.Fatal("expected core code lookup to succeed")
	}
	if definition.HTTPStatus != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized status, got %d", definition.HTTPStatus)
	}

	catalog := CatalogFromContract(
		map[generatedCode]string{
			0:     "ok",
			10001: "order not found",
		},
		map[generatedCode]int{
			0:     http.StatusOK,
			10001: http.StatusNotFound,
		},
	)
	definition, ok = catalog.LookupInt(10001)
	if !ok {
		t.Fatal("expected generated code lookup to succeed")
	}
	if definition.Code != Code(10001) || definition.Message != "order not found" || definition.HTTPStatus != http.StatusNotFound {
		t.Fatalf("unexpected generated definition: %#v", definition)
	}
}
