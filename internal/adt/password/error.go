package password

import "errors"

var (
	ErrEmptyPassword = errors.New("password is empty")
	ErrHashFailed    = errors.New("password hashing failed")
)
