package adapter

import (
	"strings"
	"testing"
)

func TestSelectTreeQueryUsesFixedTables(t *testing.T) {
	tests := []struct {
		name  string
		table Table
		want  string
	}{
		{name: "process", table: ProcTable, want: "FROM proc_term_exprs AS top"},
		{name: "pool", table: PoolTable, want: "FROM pool_term_exprs AS top"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query, err := selectTreeQuery(tt.table)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(query, tt.want) {
				t.Fatalf("selectTreeQuery() = %q, want it to contain %q", query, tt.want)
			}
		})
	}
}

func TestSelectTreeQueryRejectsUnknownTable(t *testing.T) {
	if _, err := selectTreeQuery(Table(0)); err == nil {
		t.Fatal("selectTreeQuery() accepted an unknown table")
	}
}
