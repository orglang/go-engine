package core

import (
	"fmt"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	symbol "orglang/go-engine/internal/adt/symbol/core"
	uniqsym "orglang/go-engine/internal/adt/uniqsym/core"
)

func ErrSymMissingInEnv(want uniqsym.ADT) error { return fmt.Errorf("root missing in env: %v", want) }
func errConcurrentModification(got, want seqnum.ADT) error {
	return fmt.Errorf("entity concurrent modification: want revision %v, got revision %v", want, got)
}
func ErrOptimisticUpdate(got seqnum.ADT) error {
	return fmt.Errorf("entity concurrent modification: got revision %v", got)
}
func ErrDoesNotExist(want identity.ADT) error { return fmt.Errorf("root doesn't exist: %v", want) }
func ErrMissingInEnv(want contkey.ADT) error  { return fmt.Errorf("expr missing in env: %v", want) }
func ErrMissingInCfg(want identity.ADT) error { return fmt.Errorf("root missing in cfg: %v", want) }
func ErrMissingInCtx(want symbol.ADT) error   { return fmt.Errorf("root missing in ctx: %v", want) }
func ErrPolarityUnexpected(got ExprRec) error {
	return fmt.Errorf("root polarity unexpected: %v", got.Pol())
}
func ErrPolarityMismatch(a, b ExprRec) error {
	return fmt.Errorf("root polarity mismatch: %v != %v", a.Pol(), b.Pol())
}
