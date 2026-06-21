package errors

import "strings"

type Definition struct {
	Code       Code
	Name       string
	Message    string
	HTTPStatus int
}

type Catalog struct {
	byCode map[Code]Definition
	byName map[string]Definition
}

func Definitions() []Definition {
	return []Definition{
		{Code: CodeOK, Name: "OK", Message: CodeOK.DefaultMessage(), HTTPStatus: HTTPStatus(CodeOK)},
		{Code: CodeInternal, Name: "INTERNAL", Message: CodeInternal.DefaultMessage(), HTTPStatus: HTTPStatus(CodeInternal)},
		{Code: CodeInvalidArgument, Name: "INVALID_ARGUMENT", Message: CodeInvalidArgument.DefaultMessage(), HTTPStatus: HTTPStatus(CodeInvalidArgument)},
		{Code: CodeNotFound, Name: "NOT_FOUND", Message: CodeNotFound.DefaultMessage(), HTTPStatus: HTTPStatus(CodeNotFound)},
		{Code: CodeUnauthenticated, Name: "UNAUTHENTICATED", Message: CodeUnauthenticated.DefaultMessage(), HTTPStatus: HTTPStatus(CodeUnauthenticated)},
		{Code: CodePermissionDenied, Name: "PERMISSION_DENIED", Message: CodePermissionDenied.DefaultMessage(), HTTPStatus: HTTPStatus(CodePermissionDenied)},
		{Code: CodeDeadlineExceeded, Name: "DEADLINE_EXCEEDED", Message: CodeDeadlineExceeded.DefaultMessage(), HTTPStatus: HTTPStatus(CodeDeadlineExceeded)},
		{Code: CodeUnavailable, Name: "UNAVAILABLE", Message: CodeUnavailable.DefaultMessage(), HTTPStatus: HTTPStatus(CodeUnavailable)},
		{Code: CodeFailedPrecondition, Name: "FAILED_PRECONDITION", Message: CodeFailedPrecondition.DefaultMessage(), HTTPStatus: HTTPStatus(CodeFailedPrecondition)},
	}
}

func NewCatalog(definitions ...Definition) Catalog {
	catalog := Catalog{
		byCode: map[Code]Definition{},
		byName: map[string]Definition{},
	}
	for _, definition := range definitions {
		if definition.Message == "" {
			definition.Message = definition.Code.DefaultMessage()
		}
		if definition.HTTPStatus == 0 {
			definition.HTTPStatus = HTTPStatus(definition.Code)
		}
		catalog.byCode[definition.Code] = definition
		if name := normalizeName(definition.Name); name != "" {
			catalog.byName[name] = definition
		}
	}
	return catalog
}

func NewDefaultCatalog() Catalog {
	return NewCatalog(Definitions()...)
}

func CatalogFromContract[C ~int](messages map[C]string, statuses map[C]int) Catalog {
	definitions := make([]Definition, 0, len(messages)+len(statuses))
	seen := map[Code]bool{}
	for code, message := range messages {
		value := Code(code)
		definitions = append(definitions, Definition{
			Code:       value,
			Message:    message,
			HTTPStatus: statuses[code],
		})
		seen[value] = true
	}
	for code, status := range statuses {
		value := Code(code)
		if seen[value] {
			continue
		}
		definitions = append(definitions, Definition{
			Code:       value,
			Message:    value.DefaultMessage(),
			HTTPStatus: status,
		})
	}
	return NewCatalog(definitions...)
}

func LookupCode(value int) (Definition, bool) {
	return NewDefaultCatalog().Lookup(Code(value))
}

func CodeFromInt(value int) (Code, bool) {
	definition, ok := LookupCode(value)
	return definition.Code, ok
}

func (c Catalog) Lookup(code Code) (Definition, bool) {
	if c.byCode == nil {
		return Definition{}, false
	}
	definition, ok := c.byCode[code]
	return definition, ok
}

func (c Catalog) LookupInt(code int) (Definition, bool) {
	return c.Lookup(Code(code))
}

func (c Catalog) LookupName(name string) (Definition, bool) {
	if c.byName == nil {
		return Definition{}, false
	}
	definition, ok := c.byName[normalizeName(name)]
	return definition, ok
}

func normalizeName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.TrimPrefix(name, "Code")
	name = strings.ReplaceAll(name, "-", "_")
	name = strings.ReplaceAll(name, " ", "_")
	return strings.ToUpper(name)
}
