package impvar

import "errors"

var (
	ErrDoesNotExist  = errors.New("Description import variable does not exist")
	ErrSelfReference = errors.New("Description cannot import itself")
)
