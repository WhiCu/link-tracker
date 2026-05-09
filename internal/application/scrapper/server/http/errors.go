package server

type ErrTooManyRequests struct{}

func (e *ErrTooManyRequests) Error() string { return "too many requests" }

type InternalError struct {
	Err error
}

func (e *InternalError) Error() string {
	return e.Err.Error()
}
