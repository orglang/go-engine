package adapter

import (
	"log/slog"
	"reflect"
)

type repoPgx struct {
	log *slog.Logger
}

// RepoPgx is the PostgreSQL repository adapter.
type RepoPgx = repoPgx

func NewrepoPgx(log *slog.Logger) *RepoPgx {
	name := slog.String("name", reflect.TypeFor[repoPgx]().Name())
	return &repoPgx{log: log.With(name)}
}
