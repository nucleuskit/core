package errors

type Code int

const (
	CodeOK Code = 0

	CodeInternal           Code = 1
	CodeInvalidArgument    Code = 2
	CodeNotFound           Code = 3
	CodeUnauthenticated    Code = 4
	CodePermissionDenied   Code = 5
	CodeDeadlineExceeded   Code = 6
	CodeUnavailable        Code = 7
	CodeFailedPrecondition Code = 8
)

func (c Code) Int() int {
	return int(c)
}

func (c Code) DefaultMessage() string {
	switch c {
	case CodeOK:
		return "ok"
	case CodeInvalidArgument:
		return "invalid argument"
	case CodeNotFound:
		return "not found"
	case CodeUnauthenticated:
		return "unauthenticated"
	case CodePermissionDenied:
		return "permission denied"
	case CodeDeadlineExceeded:
		return "deadline exceeded"
	case CodeUnavailable:
		return "unavailable"
	case CodeFailedPrecondition:
		return "failed precondition"
	default:
		return "internal error"
	}
}
