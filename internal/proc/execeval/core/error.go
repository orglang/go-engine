package core

import "errors"

var (
	ErrExecutionMissing       = errors.New("process execution does not exist")
	ErrConcurrentModification = errors.New("process execution was concurrently modified")
)
