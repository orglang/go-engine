package adapter

import (
	"log/slog"
	"reflect"

	"orglang/go-engine/internal/pool/ent"
)

type repoEnt struct {
	client *ent.Client
	log    *slog.Logger
}

func newRepoEnt(client *ent.Client, log *slog.Logger) *repoEnt {
	name := slog.String("name", reflect.TypeFor[repoEnt]().Name())
	return &repoEnt{client: client, log: log.With(name)}
}
