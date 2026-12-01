package adapter

import (
	"testing"

	execvar "orglang/go-engine/internal/adt/execvar/core"
)

func validEvalSnap1() EvalSnap1 {
	return EvalSnap1{RootRef: RootRef{ExecID: "execution", ExecRN: 1}}
}

func TestDataToEvalSnap1RejectsMissingSelectedPayload(t *testing.T) {
	tests := []struct {
		name string
		dto  EvalSnap1
	}{
		{name: "struct", dto: func() EvalSnap1 { d := validEvalSnap1(); d.LiabMode = int16(execvar.StructMode); return d }()},
		{name: "linear", dto: func() EvalSnap1 { d := validEvalSnap1(); d.LiabMode = int16(execvar.LinearMode); return d }()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := DataToEvalSnap1(tt.dto); err == nil {
				t.Fatal("DataToEvalSnap1() error = nil, want missing payload error")
			}
		})
	}
}

func TestDataToEvalSnap1RejectsUnknownMode(t *testing.T) {
	dto := validEvalSnap1()
	dto.LiabMode = 999
	if _, err := DataToEvalSnap1(dto); err == nil {
		t.Fatal("DataToEvalSnap1() error = nil, want unknown mode error")
	}
}
