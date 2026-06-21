package identity

import (
	"fmt"
	"os"
	"reflect"
	"strings"
)

type Service struct {
	Name        string
	Version     string
	Environment string
	Tier        string
	Owner       string
	Namespace   string
	Metadata    map[string]string
}

type Env struct {
	Name      string
	Tier      string
	Namespace string
	Metadata  map[string]string
}

type EnvLookup func(key string) (string, bool)

type EnvOption func(*envOptions)

type ValidationError struct {
	Field  string
	Reason string
}

type envOptions struct {
	prefix string
}

func FromManifest(value any) Service {
	fields := manifestFields(value)
	if !fields.IsValid() {
		return Service{}
	}
	environment := stringField(fields, "Env")
	if environment == "" {
		environment = stringField(fields, "Environment")
	}
	return Service{
		Name:        stringField(fields, "Name"),
		Version:     stringField(fields, "Version"),
		Environment: environment,
		Tier:        stringField(fields, "Tier"),
		Owner:       stringField(fields, "Owner"),
		Namespace:   stringField(fields, "Namespace"),
		Metadata:    metadataField(fields, "Metadata"),
	}
}

func ApplyEnv(service Service, lookup EnvLookup, opts ...EnvOption) Service {
	if lookup == nil {
		return service
	}
	options := envOptions{prefix: "NUCLEUS_"}
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}
	applyStringEnv(lookup, options.prefix+"SERVICE_NAME", &service.Name)
	applyStringEnv(lookup, options.prefix+"SERVICE_VERSION", &service.Version)
	applyStringEnv(lookup, options.prefix+"SERVICE_ENV", &service.Environment)
	applyStringEnv(lookup, options.prefix+"SERVICE_TIER", &service.Tier)
	applyStringEnv(lookup, options.prefix+"SERVICE_OWNER", &service.Owner)
	applyStringEnv(lookup, options.prefix+"SERVICE_NAMESPACE", &service.Namespace)
	return service
}

func ApplyOSEnv(service Service, opts ...EnvOption) Service {
	return ApplyEnv(service, os.LookupEnv, opts...)
}

func WithEnvPrefix(prefix string) EnvOption {
	return func(options *envOptions) {
		options.prefix = prefix
	}
}

func (s Service) RuntimeEnv() Env {
	return Env{
		Name:      s.Environment,
		Tier:      s.Tier,
		Namespace: s.Namespace,
		Metadata:  cloneMetadata(s.Metadata),
	}
}

func (s Service) Validate() bool {
	return len(s.ValidationErrors()) == 0
}

func (s Service) ValidationErrors() []error {
	var errs []error
	if strings.TrimSpace(s.Name) == "" {
		errs = append(errs, ValidationError{Field: "name", Reason: "is required"})
	}
	if strings.TrimSpace(s.Version) == "" {
		errs = append(errs, ValidationError{Field: "version", Reason: "is required"})
	}
	return errs
}

func (e ValidationError) Error() string {
	if e.Field == "" {
		return e.Reason
	}
	if e.Reason == "" {
		return e.Field
	}
	return e.Field + " " + e.Reason
}

func manifestFields(value any) reflect.Value {
	if value == nil {
		return reflect.Value{}
	}
	fields := reflect.ValueOf(value)
	for fields.Kind() == reflect.Pointer {
		if fields.IsNil() {
			return reflect.Value{}
		}
		fields = fields.Elem()
	}
	if fields.Kind() != reflect.Struct {
		return reflect.Value{}
	}
	if service := fields.FieldByName("Service"); service.IsValid() {
		for service.Kind() == reflect.Pointer {
			if service.IsNil() {
				return reflect.Value{}
			}
			service = service.Elem()
		}
		if service.Kind() == reflect.Struct {
			return service
		}
	}
	return fields
}

func stringField(fields reflect.Value, name string) string {
	field := fields.FieldByName(name)
	if !field.IsValid() || field.Kind() != reflect.String {
		return ""
	}
	return field.String()
}

func metadataField(fields reflect.Value, name string) map[string]string {
	field := fields.FieldByName(name)
	if !field.IsValid() || field.Kind() != reflect.Map || field.Type().Key().Kind() != reflect.String {
		return nil
	}
	metadata := map[string]string{}
	iter := field.MapRange()
	for iter.Next() {
		value := iter.Value()
		for value.Kind() == reflect.Interface {
			if value.IsNil() {
				value = reflect.Value{}
				break
			}
			value = value.Elem()
		}
		if !value.IsValid() {
			continue
		}
		switch value.Kind() {
		case reflect.String:
			metadata[iter.Key().String()] = value.String()
		case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
			reflect.Float32, reflect.Float64:
			metadata[iter.Key().String()] = fmt.Sprint(value.Interface())
		}
	}
	if len(metadata) == 0 {
		return nil
	}
	return metadata
}

func applyStringEnv(lookup EnvLookup, key string, target *string) {
	if value, ok := lookup(key); ok {
		*target = value
	}
}

func cloneMetadata(metadata map[string]string) map[string]string {
	if len(metadata) == 0 {
		return nil
	}
	clone := make(map[string]string, len(metadata))
	for key, value := range metadata {
		clone[key] = value
	}
	return clone
}
