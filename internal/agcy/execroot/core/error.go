package core

import "errors"

var (
	ErrEmptyPassword          = errors.New("password is empty")
	ErrConcurrentModification = errors.New("AgcyRoot was concurrently modified")
)
