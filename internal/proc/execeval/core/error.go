package core

import "errors"

var (
	ErrExecutionMissing                = errors.New("process execution does not exist")
	ErrConcurrentModification          = errors.New("process execution was concurrently modified")
	ErrDriveExecSectionsNotImplemented = errors.New("DriveExec aggregate sections are not implemented yet")
	ErrInvalidExecutionPointer         = errors.New("invalid execution root pointer")
)
