package core

import (
	"errors"

	adtpassword "orglang/go-engine/internal/adt/password"
)

var (
	ErrEmptyPassword       = adtpassword.ErrEmptyPassword
	ErrHashFailed          = adtpassword.ErrHashFailed
	ErrUnsupportedCredType = errors.New("unsupported credential type")
)
