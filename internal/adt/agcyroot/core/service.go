package core

import "orglang/go-engine/internal/lib/tx"

type service struct {
	rootRepo   Repo
	transactor tx.Transactor
}

// ServiceDeps contains the dependencies required by the Agency service.
type ServiceDeps struct {
	RootRepo   Repo
	Transactor tx.Transactor
}

// NewService creates an Agency service.
func NewService(deps ServiceDeps) API {
	return &service{rootRepo: deps.RootRepo, transactor: deps.Transactor}
}

var _ API = (*service)(nil)
