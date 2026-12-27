package core

type service struct{}

// ServiceDeps contains dependencies required by the AgcyRoot service.
type ServiceDeps struct{}

// NewService creates the AgcyRoot service.
func NewService(_ ServiceDeps) API {
	return &service{}
}

var _ API = (*service)(nil)
