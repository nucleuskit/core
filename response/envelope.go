package response

import (
	stderrors "errors"
)

type Envelope struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	TraceID string `json:"trace_id,omitempty"`
}

func OK(data any, traceID string) Envelope {
	return Envelope{
		Code:    0,
		Message: "ok",
		Data:    data,
		TraceID: traceID,
	}
}

func Error(err error, traceID string) Envelope {
	if err == nil {
		return OK(nil, traceID)
	}

	var coded interface {
		ResponseCode() int
		ResponseMessage() string
	}
	if stderrors.As(err, &coded) {
		return Envelope{
			Code:    coded.ResponseCode(),
			Message: coded.ResponseMessage(),
			TraceID: traceID,
		}
	}

	return Envelope{
		Code:    1,
		Message: "internal error",
		TraceID: traceID,
	}
}
