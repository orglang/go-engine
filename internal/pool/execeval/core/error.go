package core

import "errors"

var (
	ErrExecutionMissing                = errors.New("pool execution does not exist")
	ErrConcurrentModification          = errors.New("pool execution was concurrently modified")
	ErrDriveExecSectionsNotImplemented = errors.New("DriveExec aggregate sections are not implemented yet")
	ErrInvalidExecutionPointer         = errors.New("invalid execution root pointer")
)
