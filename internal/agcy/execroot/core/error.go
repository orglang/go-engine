package core

import (
	"errors"

	execcred "orglang/go-engine/internal/agcy/execcred/core"
)

var (
	ErrEmptyPassword          = execcred.ErrEmptyPassword
	ErrHashFailed             = execcred.ErrHashFailed
	ErrUnsupportedCredType    = execcred.ErrUnsupportedCredType
	ErrConcurrentModification = errors.New("AgcyRoot was concurrently modified")
)
