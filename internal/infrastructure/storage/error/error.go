package srgerror

import "errors"

// TODO: доработать ошибки, добавить обертки для внутренних ошибок (например, ошибок БД).
var (
	ErrStorageInternal   = errors.New("internal error")
	ErrChatNotFound      = errors.New("chat not found")
	ErrChatAlreadyExists = errors.New("chat already exists")
	ErrLinkNotFound      = errors.New("link not found")
	ErrLinkAlreadyExists = errors.New("link already tracked")
)
