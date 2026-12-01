package core

import (
	"bytes"
	"testing"

	"orglang/go-engine/internal/adt/uniqsym"
)

func TestExprSpawnContentKeyIgnoresProcExecQNOrder(t *testing.T) {
	procQN, err := uniqsym.ConvertFromString("example.worker")
	if err != nil {
		t.Fatal(err)
	}
	first, err := uniqsym.ConvertFromString("example.first")
	if err != nil {
		t.Fatal(err)
	}
	second, err := uniqsym.ConvertFromString("example.second")
	if err != nil {
		t.Fatal(err)
	}

	left := ExprSpawnSpec{ProcTermQN: procQN, ProcExecQNs: []uniqsym.ADT{first, second}}
	right := ExprSpawnSpec{ProcTermQN: procQN, ProcExecQNs: []uniqsym.ADT{second, first}}

	leftKey, leftJSON, err := ExprContentKey(left)
	if err != nil {
		t.Fatal(err)
	}
	rightKey, rightJSON, err := ExprContentKey(right)
	if err != nil {
		t.Fatal(err)
	}
	if leftKey != rightKey || !bytes.Equal(leftJSON, rightJSON) {
		t.Fatalf("unordered ProcExecQNs changed content identity: (%v, %s) != (%v, %s)", leftKey, leftJSON, rightKey, rightJSON)
	}
}
