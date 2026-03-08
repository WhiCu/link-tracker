package clterror

import (
	"fmt"
)

// var (
// 	ErrUnexpectedStatus = errors.New("неожиданный статус ответа от сервера")
// )

type ErrUnexpectedStatus struct {
	Code int
}

func (e *ErrUnexpectedStatus) Error() string {
	return fmt.Sprintf("unexpected status code: %d", e.Code)
}

func NewUnexpectedStatusError(code int) error {
	return &ErrUnexpectedStatus{Code: code}
}
