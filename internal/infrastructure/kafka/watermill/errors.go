package watermill

type NonRetryableError struct {
	Err error
}

func NewNonRetryableError(err error) *NonRetryableError {
	return &NonRetryableError{Err: err}
}

func (e *NonRetryableError) Error() string {
	return e.Err.Error()
}
