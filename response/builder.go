package response

type Builder struct {
	traceID string
}

func NewBuilder(traceID string) Builder {
	return Builder{traceID: traceID}
}

func (b Builder) OK(data any) Envelope {
	return OK(data, b.traceID)
}

func (b Builder) Error(err error) Envelope {
	return Error(err, b.traceID)
}
