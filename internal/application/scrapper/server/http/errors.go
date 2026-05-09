package server

type TooManyRequestsError struct{}

func (e *TooManyRequestsError) Error() string { return "too many requests" }

type InternalError struct {
	Err error
}

func (e *InternalError) Error() string {
	return e.Err.Error()
}
