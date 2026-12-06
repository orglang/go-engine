package adapter

import (
	"testing"

	pooldesctype "orglang/go-engine/internal/pool/desctype/core"
	procdesctype "orglang/go-engine/internal/proc/desctype/core"
)

func TestParseProgramAndConvertToCore(t *testing.T) {
	const source = `pool type PoolA { plus (ProcA ProcB) { one } }
proc type ProcA { tensor { one } { plus { @ok { one } @fail { link PoolA } } } }`

	ast, err := parseProgram(source)
	if err != nil {
		t.Fatalf("parse program: %v", err)
	}
	spec, err := programASTToCore(ast)
	if err != nil {
		t.Fatalf("convert program: %v", err)
	}
	if len(spec.Pools) != 1 || len(spec.Procs) != 1 {
		t.Fatalf("unexpected definition counts: pools=%d procs=%d", len(spec.Pools), len(spec.Procs))
	}
	if spec.Pools[0].TypeName != "PoolA" {
		t.Fatalf("unexpected pool type name: %q", spec.Pools[0].TypeName)
	}
	if spec.Procs[0].TypeName != "ProcA" {
		t.Fatalf("unexpected proc type name: %q", spec.Procs[0].TypeName)
	}
	if _, ok := spec.Pools[0].TypeExpr.(pooldesctype.PlusSpec); !ok {
		t.Fatalf("unexpected pool expression type: %T", spec.Pools[0].TypeExpr)
	}
	procExpr, ok := spec.Procs[0].TypeExpr.(procdesctype.TensorSpec)
	if !ok {
		t.Fatalf("unexpected process expression type: %T", spec.Procs[0].TypeExpr)
	}
	if _, ok := procExpr.Cont.(procdesctype.PlusSpec); !ok {
		t.Fatalf("unexpected process continuation type: %T", procExpr.Cont)
	}
}

func TestParseProgramRejectsUnknownExpression(t *testing.T) {
	if _, err := parseProgram("unknown type Foo { one }"); err == nil {
		t.Fatal("expected parser error for unknown declaration")
	}
}
