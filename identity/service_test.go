package identity

import (
	"strings"
	"testing"
)

func TestFromManifestCopiesServiceIdentityFields(t *testing.T) {
	manifestService := struct {
		Name      string
		Version   string
		Env       string
		Tier      string
		Owner     string
		Namespace string
		Metadata  map[string]string
	}{
		Name:      "orders",
		Version:   "1.2.3",
		Env:       "prod",
		Tier:      "critical",
		Owner:     "checkout",
		Namespace: "payments",
		Metadata: map[string]string{
			"team": "checkout",
			"repo": "orders-api",
		},
	}

	service := FromManifest(manifestService)

	if service.Name != "orders" ||
		service.Version != "1.2.3" ||
		service.Environment != "prod" ||
		service.Tier != "critical" ||
		service.Owner != "checkout" ||
		service.Namespace != "payments" {
		t.Fatalf("unexpected service identity: %#v", service)
	}
	if service.Metadata["team"] != "checkout" || service.Metadata["repo"] != "orders-api" {
		t.Fatalf("unexpected metadata: %#v", service.Metadata)
	}

	manifestService.Metadata["team"] = "mutated"
	if service.Metadata["team"] != "checkout" {
		t.Fatalf("metadata should be cloned, got %#v", service.Metadata)
	}
}

func TestApplyEnvOverridesServiceIdentityFromExplicitLookup(t *testing.T) {
	service := Service{
		Name:        "orders",
		Version:     "1.0.0",
		Environment: "dev",
		Tier:        "standard",
		Owner:       "checkout",
		Namespace:   "local",
	}
	lookup := func(key string) (string, bool) {
		values := map[string]string{
			"APP_SERVICE_NAME":      "billing",
			"APP_SERVICE_VERSION":   "2.0.0",
			"APP_SERVICE_ENV":       "prod",
			"APP_SERVICE_TIER":      "critical",
			"APP_SERVICE_OWNER":     "platform",
			"APP_SERVICE_NAMESPACE": "payments",
		}
		value, ok := values[key]
		return value, ok
	}

	service = ApplyEnv(service, lookup, WithEnvPrefix("APP_"))

	if service.Name != "billing" ||
		service.Version != "2.0.0" ||
		service.Environment != "prod" ||
		service.Tier != "critical" ||
		service.Owner != "platform" ||
		service.Namespace != "payments" {
		t.Fatalf("unexpected env-overridden service: %#v", service)
	}
}

func TestValidatePreservesBoolAndReturnsReasons(t *testing.T) {
	service := Service{Environment: "prod"}

	if service.Validate() {
		t.Fatal("Validate should remain false for missing required identity fields")
	}

	errs := service.ValidationErrors()
	if len(errs) != 2 {
		t.Fatalf("expected 2 validation errors, got %d: %#v", len(errs), errs)
	}
	messages := []string{errs[0].Error(), errs[1].Error()}
	joined := strings.Join(messages, "\n")
	if !strings.Contains(joined, "name is required") || !strings.Contains(joined, "version is required") {
		t.Fatalf("validation errors should include field reasons, got %q", joined)
	}
}
