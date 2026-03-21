package srgerror

import "errors"

var (
	ErrStorageInternal     = errors.New("internal error")
	ErrChatNotFound        = errors.New("chat not found")
	ErrChatAlreadyExists   = errors.New("chat already exists")
	ErrLinkNotFound        = errors.New("link not found")
	ErrLinkAlreadyExists   = errors.New("link already tracked")
	ErrTagNotFound         = errors.New("tag not found")
	ErrTagAlreadyExists    = errors.New("tag already exists")
	ErrFilterNotFound      = errors.New("filter not found")
	ErrFilterAlreadyExists = errors.New("filter already exists")
)
