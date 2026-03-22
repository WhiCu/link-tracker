package clterror

import (
	"fmt"
)

type UnexpectedStatusError struct {
	Code int
}

func (e *UnexpectedStatusError) Error() string {
	return fmt.Sprintf("unexpected status code: %d", e.Code)
}

func NewUnexpectedStatusError(code int) error {
	return &UnexpectedStatusError{Code: code}
}
