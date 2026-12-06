package adapter

import (
	"log/slog"
	"reflect"
)

type repoPgx struct {
	log *slog.Logger
}

func NewRepoPgx(log *slog.Logger) *repoPgx {
	name := slog.String("name", reflect.TypeFor[repoPgx]().Name())
	return &repoPgx{log: log.With(name)}
}
