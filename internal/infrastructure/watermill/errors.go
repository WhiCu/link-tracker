package watermill

type NonRetryableError struct {
	Err error
}

func (e *NonRetryableError) Error() string {
	return e.Err.Error()
}

func NewNonRetryableError(err error) *NonRetryableError {
	return &NonRetryableError{Err: err}
}
