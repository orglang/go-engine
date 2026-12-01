package adapter

import (
	"database/sql"
	"testing"

	option "orglang/go-engine/internal/adt/option/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
)

func TestConvertOptionToNullInt(t *testing.T) {
	tests := []struct {
		name string
		in   option.ADT[seqnum.ADT]
		want sql.Null[int64]
	}{
		{name: "nil"},
		{name: "none", in: option.None[seqnum.ADT]()},
		{name: "some", in: option.Some(seqnum.ADT(7)), want: sql.Null[int64]{V: 7, Valid: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ConvertOptionToNullInt(tt.in); got != tt.want {
				t.Fatalf("ConvertOptionToNullInt() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestConvertFromNullIntMapsNullToZero(t *testing.T) {
	if got := ConvertFromNullInt(sql.NullInt64{}); got != seqnum.Zero {
		t.Fatalf("ConvertFromNullInt(NULL) = %v, want Zero", got)
	}
	if got := ConvertFromNullInt(sql.NullInt64{Int64: 0, Valid: true}); got != seqnum.Zero {
		t.Fatalf("ConvertFromNullInt(0) = %v, want Zero", got)
	}
}
