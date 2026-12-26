package core

import (
	"errors"

	execcred "orglang/go-engine/internal/agcy/execcred/core"
	execsess "orglang/go-engine/internal/agcy/execsess/core"
)

var (
	ErrEmptyPassword                = execcred.ErrEmptyPassword
	ErrHashFailed                   = execcred.ErrHashFailed
	ErrUnsupportedCredType          = execcred.ErrUnsupportedCredType
	ErrInvalidCredentials           = errors.New("invalid credentials")
	ErrSessionTokenGenerationFailed = execsess.ErrTokenGenerationFailed
	ErrConcurrentModification       = errors.New("AgcyRoot was concurrently modified")
)
