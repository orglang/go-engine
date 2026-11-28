package core

type ExprSpec interface {
	IsPoolExpr()
}

type StepSpec struct {
	RootRef  execroot.RootRef
	PoolExpr ExprSpec
}
