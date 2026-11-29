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

	var dto webapi.ProcTypeExprSpec
	if err := dto.FromProcTypePlusSpec(webapi.ProcTypePlusSpec{Choices: []webapi.ProcTypeChoiceSpec{
		{LabQn: "choice.same", ContExpr: one},
		{LabQn: "choice.same", ContExpr: one},
	}}); err != nil {
		t.Fatal(err)
	}

	if _, err := exprSpecFromGenerated(dto); err == nil {
		t.Fatal("expected duplicate choice label error")
	}
}
