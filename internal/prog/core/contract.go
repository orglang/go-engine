package core

type API interface {
	Create(Spec) error
}
