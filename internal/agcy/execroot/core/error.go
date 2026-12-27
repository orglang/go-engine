package core

import "errors"

var ErrConcurrentModification = errors.New("AgcyRoot was concurrently modified")
