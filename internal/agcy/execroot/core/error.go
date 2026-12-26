package core

import "errors"

var (
	ErrEmptyPassword     = errors.New("password is empty")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidPasswordHash = errors.New("invalid password hash")
)
