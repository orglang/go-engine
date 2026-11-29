package adapter

import (
	"testing"

	webapi "orglang/go-engine/internal/app/web/api"
)

func TestExprSpecFromGeneratedRejectsDuplicateChoiceLabels(t *testing.T) {
	var one webapi.ProcTypeExprSpec
	if err := one.FromProcTypeOneSpec(webapi.ProcTypeOneSpec{}); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		encode func(*webapi.ProcTypeExprSpec) error
	}{
		{name: "plus", encode: func(dto *webapi.ProcTypeExprSpec) error {
			return dto.FromProcTypePlusSpec(webapi.ProcTypePlusSpec{Choices: []webapi.ProcTypeChoiceSpec{
				{LabQn: "choice.same", ContExpr: one},
				{LabQn: "choice.same", ContExpr: one},
			}})
		}},
		{name: "with", encode: func(dto *webapi.ProcTypeExprSpec) error {
			return dto.FromProcTypeWithSpec(webapi.ProcTypeWithSpec{Choices: []webapi.ProcTypeChoiceSpec{
				{LabQn: "choice.same", ContExpr: one},
				{LabQn: "choice.same", ContExpr: one},
			}})
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var dto webapi.ProcTypeExprSpec
			if err := test.encode(&dto); err != nil {
				t.Fatal(err)
			}
			if _, err := exprSpecFromGenerated(dto); err == nil {
				t.Fatal("expected duplicate choice label error")
			}
		})
	}
}
