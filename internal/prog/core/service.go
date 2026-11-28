package core

import (
	"log/slog"
)

type service struct {
	log *slog.Logger
}

// NewService constructs the program service.
func NewService(log *slog.Logger) API {
	return &service{log: log}
}
