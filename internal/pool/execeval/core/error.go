package core

import "errors"

var (
	ErrExecutionMissing       = errors.New("pool execution does not exist")
	ErrConcurrentModification = errors.New("pool execution was concurrently modified")
)
