package core

import (
	"fmt"
)

func ErrUnexpectedExprSpecType(got ExprSpec) error {
	return fmt.Errorf("expr spec unexpected: %T%+v", got, got)
}

func ErrUnexpectedExprRecType(got ExprRec) error {
	return fmt.Errorf("expr rec unexpected: %T%+v", got, got)
}

func ErrExprKindUnexpected(got ExprKind) error {
	return fmt.Errorf("expr kind unexpected: %v", got)
}
