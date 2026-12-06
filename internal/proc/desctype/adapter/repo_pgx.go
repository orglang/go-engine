package adapter

import (
	"log/slog"
	"reflect"
)

type RepoPgx struct {
	log *slog.Logger
}

func NewRepoPgx(log *slog.Logger) *RepoPgx {
	name := slog.String("name", reflect.TypeFor[RepoPgx]().Name())
	return &RepoPgx{log: log.With(name)}
}
