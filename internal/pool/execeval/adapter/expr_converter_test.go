package adapter

import "testing"

func TestDataToExprSpecRejectsMissingPayload(t *testing.T) {
	tests := []struct {
		name string
		dto  ExprSpec
	}{
		{name: "acquire", dto: ExprSpec{K: AcquireKind}},
		{name: "accept", dto: ExprSpec{K: AcceptKind}},
		{name: "hire", dto: ExprSpec{K: HireKind}},
		{name: "apply", dto: ExprSpec{K: ApplyKind}},
		{name: "release", dto: ExprSpec{K: ReleaseKind}},
		{name: "detach", dto: ExprSpec{K: DetachKind}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := DataToExprSpec(tt.dto); err == nil {
				t.Fatal("DataToExprSpec() error = nil, want missing payload error")
			}
		})
	}
}

func TestDataToExprRecRejectsMissingPayload(t *testing.T) {
	tests := []struct {
		name string
		dto  ExprRec
	}{
		{name: "acquire", dto: ExprRec{K: AcquireKind}},
		{name: "accept", dto: ExprRec{K: AcceptKind}},
		{name: "hire", dto: ExprRec{K: HireKind}},
		{name: "apply", dto: ExprRec{K: ApplyKind}},
		{name: "release", dto: ExprRec{K: ReleaseKind}},
		{name: "detach", dto: ExprRec{K: DetachKind}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := DataToExprRec(tt.dto); err == nil {
				t.Fatal("DataToExprRec() error = nil, want missing payload error")
			}
		})
	}
}

func TestDataToExprRejectsUnknownKind(t *testing.T) {
	if _, err := DataToExprSpec(ExprSpec{K: ExprKind(999)}); err == nil {
		t.Fatal("DataToExprSpec() error = nil, want unexpected kind error")
	}
	if _, err := DataToExprRec(ExprRec{K: ExprKind(999)}); err == nil {
		t.Fatal("DataToExprRec() error = nil, want unexpected kind error")
	}
}

func TestDataFromExprRecRejectsNilRecord(t *testing.T) {
	if _, err := DataFromExprRec(nil); err == nil {
		t.Fatal("DataFromExprRec() error = nil, want nil record error")
	}
}
