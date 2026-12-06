package adapter

import (
	"log/slog"
	"reflect"

	"orglang/go-engine/internal/pool/ent"
)

type RepoEnt struct {
	client *ent.Client
	log    *slog.Logger
}

func NewRepoEnt(client *ent.Client, log *slog.Logger) *RepoEnt {
	name := slog.String("name", reflect.TypeFor[RepoEnt]().Name())
	return &RepoEnt{client: client, log: log.With(name)}
}
