package franzgo

import "errors"

type NonRetryableError struct {
	err error
}

func NewNonRetryableError(err error) error {
	if err == nil {
		err = errors.New("non-retryable error")
	}
	return &NonRetryableError{err: err}
}

func (e *NonRetryableError) Error() string { return e.err.Error() }
func (e *NonRetryableError) Unwrap() error { return e.err }

func IsNonRetryableError(err error) bool {
	var nre *NonRetryableError
	return errors.As(err, &nre)
}
