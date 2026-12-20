package core

import "errors"

var (
	ErrInvalidImportSpec   = errors.New("invalid execution import specification")
	ErrImportAliasConflict = errors.New("execution import alias is already assigned")
	ErrImportTargetMissing = errors.New("execution import target does not exist")
)
