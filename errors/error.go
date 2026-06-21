package errors

import (
	stderrors "errors"
	"fmt"
)

type CodeError struct {
	Code    Code
	Message string
	Cause   error

	reason   string
	metadata map[string]string
}

func New(code Code, message string) *CodeError {
	if message == "" {
		message = code.DefaultMessage()
	}
	return &CodeError{Code: code, Message: message}
}

func Wrap(code Code, message string, cause error) *CodeError {
	err := New(code, message)
	err.Cause = cause
	return err
}

func Newf(code Code, format string, args ...any) *CodeError {
	return New(code, fmt.Sprintf(format, args...))
}

func Wrapf(code Code, cause error, format string, args ...any) *CodeError {
	return Wrap(code, fmt.Sprintf(format, args...), cause)
}

func CodeFromError(err error) (Code, bool) {
	if err == nil {
		return CodeOK, true
	}
	var codeErr *CodeError
	if stderrors.As(err, &codeErr) {
		return codeErr.Code, true
	}
	var coded interface {
		ResponseCode() int
	}
	if stderrors.As(err, &coded) {
		return Code(coded.ResponseCode()), true
	}
	return CodeInternal, false
}

func CodeOf(err error) Code {
	code, _ := CodeFromError(err)
	return code
}

func Is(err error, code Code) bool {
	found, ok := CodeFromError(err)
	return ok && found == code
}

func (e *CodeError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Cause == nil {
		return e.Message
	}
	return fmt.Sprintf("%s: %v", e.Message, e.Cause)
}

func (e *CodeError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

func (e *CodeError) Is(target error) bool {
	if e == nil || target == nil {
		return e == target
	}
	var targetCode *CodeError
	if stderrors.As(target, &targetCode) {
		return e.Code == targetCode.Code
	}
	return false
}

func (e *CodeError) ResponseCode() int {
	if e == nil {
		return CodeInternal.Int()
	}
	return e.Code.Int()
}

func (e *CodeError) ResponseMessage() string {
	if e == nil {
		return CodeInternal.DefaultMessage()
	}
	return e.Message
}

func (e *CodeError) WithReason(reason string) *CodeError {
	if e == nil {
		return nil
	}
	e.reason = reason
	return e
}

func (e *CodeError) Reason() string {
	if e == nil {
		return ""
	}
	return e.reason
}

func (e *CodeError) WithMetadata(key string, value string) *CodeError {
	if e == nil || key == "" {
		return e
	}
	if e.metadata == nil {
		e.metadata = map[string]string{}
	}
	e.metadata[key] = value
	return e
}

func (e *CodeError) WithMetadataMap(metadata map[string]string) *CodeError {
	if e == nil {
		return nil
	}
	if len(metadata) == 0 {
		return e
	}
	if e.metadata == nil {
		e.metadata = make(map[string]string, len(metadata))
	}
	for key, value := range metadata {
		if key == "" {
			continue
		}
		e.metadata[key] = value
	}
	return e
}

func (e *CodeError) Metadata() map[string]string {
	if e == nil {
		return map[string]string{}
	}
	return cloneMetadata(e.metadata)
}

func (e *CodeError) MetadataValue(key string) string {
	if e == nil || e.metadata == nil {
		return ""
	}
	return e.metadata[key]
}

func cloneMetadata(metadata map[string]string) map[string]string {
	copied := make(map[string]string, len(metadata))
	for key, value := range metadata {
		copied[key] = value
	}
	return copied
}
