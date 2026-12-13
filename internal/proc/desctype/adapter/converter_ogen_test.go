package adapter

import (
	"testing"

	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	desctype "orglang/go-engine/internal/proc/desctype/core"
)

func TestProcTypeExprOgenRoundTrip(t *testing.T) {
	link := &ogenapi.ProcDescTypeExprSpec{}
	link.OneOf.SetProcDescTypeLinkSpec(ogenapi.ProcDescTypeLinkSpec{TypeQn: "domain.type"})
	one := &ogenapi.ProcDescTypeExprSpec{}
	one.OneOf.SetProcDescTypeOneSpec(ogenapi.ProcDescTypeOneSpec{})
	tensor := &ogenapi.ProcDescTypeExprSpec{}
	tensor.OneOf.SetProcDescTypeTensorSpec(ogenapi.ProcDescTypeTensorSpec{ValExpr: one, ContExpr: link})
	lolli := &ogenapi.ProcDescTypeExprSpec{}
	lolli.OneOf.SetProcDescTypeLolliSpec(ogenapi.ProcDescTypeLolliSpec{ValExpr: link, ContExpr: one})
	plus := &ogenapi.ProcDescTypeExprSpec{}
	plus.OneOf.SetProcDescTypePlusSpec(ogenapi.ProcDescTypePlusSpec{
		MatchExprs: []ogenapi.ProcDescTypeMatchSpec{{PatExpr: testPatternExpr("choice_a"), ContExpr: tensor}},
	})
	with := &ogenapi.ProcDescTypeExprSpec{}
	with.OneOf.SetProcDescTypeWithSpec(ogenapi.ProcDescTypeWithSpec{
		MatchExprs: []ogenapi.ProcDescTypeMatchSpec{{PatExpr: testPatternExpr("choice_a"), ContExpr: lolli}},
	})
	up := &ogenapi.ProcDescTypeExprSpec{}
	up.OneOf.SetProcDescTypeUpSpec(ogenapi.ProcDescTypeUpSpec{ContExpr: link})
	down := &ogenapi.ProcDescTypeExprSpec{}
	down.OneOf.SetProcDescTypeDownSpec(ogenapi.ProcDescTypeDownSpec{ContExpr: one})

	tests := []struct {
		name string
		dto  *ogenapi.ProcDescTypeExprSpec
		want any
	}{
		{name: "one", dto: one, want: desctype.OneSpec{}},
		{name: "link", dto: link, want: desctype.LinkSpec{}},
		{name: "tensor", dto: tensor, want: desctype.TensorSpec{}},
		{name: "lolli", dto: lolli, want: desctype.LolliSpec{}},
		{name: "plus", dto: plus, want: desctype.PlusSpec{}},
		{name: "with", dto: with, want: desctype.WithSpec{}},
		{name: "up", dto: up, want: desctype.UpSpec{}},
		{name: "down", dto: down, want: desctype.DownSpec{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec, err := procTypeExprFromOgen(tt.dto)
			if err != nil {
				t.Fatalf("convert Ogen expression: %v", err)
			}
			switch tt.want.(type) {
			case desctype.OneSpec:
				if _, ok := spec.(desctype.OneSpec); !ok {
					t.Fatalf("unexpected expression %T", spec)
				}
			case desctype.LinkSpec:
				got, ok := spec.(desctype.LinkSpec)
				if !ok || uniqsym.ConvertToString(got.TypeQN) != "domain.type" {
					t.Fatalf("unexpected link expression: %#v", spec)
				}
			case desctype.TensorSpec:
				if _, ok := spec.(desctype.TensorSpec); !ok {
					t.Fatalf("unexpected expression %T", spec)
				}
			case desctype.LolliSpec:
				if _, ok := spec.(desctype.LolliSpec); !ok {
					t.Fatalf("unexpected expression %T", spec)
				}
			case desctype.PlusSpec:
				got, ok := spec.(desctype.PlusSpec)
				if !ok || len(got.Choices) != 1 {
					t.Fatalf("unexpected plus expression: %#v", spec)
				}
			case desctype.WithSpec:
				got, ok := spec.(desctype.WithSpec)
				if !ok || len(got.Choices) != 1 {
					t.Fatalf("unexpected with expression: %#v", spec)
				}
			case desctype.UpSpec:
				if _, ok := spec.(desctype.UpSpec); !ok {
					t.Fatalf("unexpected expression %T", spec)
				}
			case desctype.DownSpec:
				if _, ok := spec.(desctype.DownSpec); !ok {
					t.Fatalf("unexpected expression %T", spec)
				}
			default:
				t.Fatalf("unexpected expected expression type %T", tt.want)
			}
			roundTrip, err := procTypeExprToOgen(spec)
			if err != nil {
				t.Fatalf("convert expression to Ogen: %v", err)
			}
			if roundTrip.OneOf.Type != tt.dto.OneOf.Type {
				t.Fatalf("round-trip kind = %q, want %q", roundTrip.OneOf.Type, tt.dto.OneOf.Type)
			}
		})
	}
}

func TestProcTypeExprFromOgenRejectsMissingAndUnknown(t *testing.T) {
	if _, err := procTypeExprFromOgen(nil); err == nil {
		t.Fatal("expected missing expression error")
	}
	dto := &ogenapi.ProcDescTypeExprSpec{}
	dto.OneOf.Type = ogenapi.ProcDescTypeExprSpecSumType("unknown")
	if _, err := procTypeExprFromOgen(dto); err == nil {
		t.Fatal("expected unsupported expression error")
	}
}

func testPatternExpr(value string) ogenapi.AnyPatternExprSpec {
	var sum ogenapi.AnyPatternExprSpecSum
	sum.SetAnyPatternSymbolSpec(ogenapi.AnyPatternSymbolSpec{Value: ogenapi.AnySymbol(value)})
	return ogenapi.AnyPatternExprSpec{OneOf: sum}
}
