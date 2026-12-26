package core

import "errors"

var (
	ErrEmptyPassword          = errors.New("password is empty")
	ErrInvalidCredentials     = errors.New("invalid credentials")
	ErrConcurrentModification = errors.New("AgcyRoot was concurrently modified")
)
