package impvar

import "errors"

var (
	ErrDoesNotExist  = errors.New("description import variable does not exist")
	ErrSelfReference = errors.New("description cannot import itself")
)
