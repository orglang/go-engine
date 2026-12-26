package core

import "errors"

var (
	ErrEmptyPassword                = errors.New("password is empty")
	ErrInvalidCredentials           = errors.New("invalid credentials")
	ErrPasswordHashFailed           = errors.New("password hashing failed")
	ErrSessionTokenGenerationFailed = errors.New("session token generation failed")
	ErrConcurrentModification       = errors.New("AgcyRoot was concurrently modified")
)
