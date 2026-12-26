package core

import (
	"errors"

	execcred "orglang/go-engine/internal/agcy/execcred/core"
	execsess "orglang/go-engine/internal/agcy/execsess/core"
)

var (
	ErrEmptyPassword                = execcred.ErrEmptyPassword
	ErrInvalidCredentials           = errors.New("invalid credentials")
	ErrPasswordHashFailed           = execcred.ErrHashFailed
	ErrSessionTokenGenerationFailed = execsess.ErrTokenGenerationFailed
	ErrConcurrentModification       = errors.New("AgcyRoot was concurrently modified")
)
