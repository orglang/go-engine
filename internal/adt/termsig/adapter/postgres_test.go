package adapter

import "testing"

func TestSignatureQueriesUseFixedTables(t *testing.T) {
	tests := []struct {
		name       string
		table      Table
		insertWant string
		selectWant string
	}{
		{
			name:       "process",
			table:      ProcTable,
			insertWant: "INSERT INTO proc_term_sigs",
			selectWant: "SELECT kind,spec FROM proc_term_sigs",
		},
		{
			name:       "pool",
			table:      PoolTable,
			insertWant: "INSERT INTO pool_term_sigs",
			selectWant: "SELECT kind,spec FROM pool_term_sigs",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			insert, err := insertSignatureQuery(tt.table)
			if err != nil {
				t.Fatal(err)
			}
			if insert != tt.insertWant+" (sig_ck, kind, spec) VALUES ($1,$2,$3) ON CONFLICT (sig_ck) DO NOTHING" {
				t.Fatalf("insertSignatureQuery() = %q", insert)
			}

			selectQuery, err := selectSignatureQuery(tt.table)
			if err != nil {
				t.Fatal(err)
			}
			if selectQuery != tt.selectWant+" WHERE sig_ck=$1" {
				t.Fatalf("selectSignatureQuery() = %q", selectQuery)
			}
		})
	}
}

func TestSignatureQueriesRejectUnknownTable(t *testing.T) {
	if _, err := insertSignatureQuery(Table(0)); err == nil {
		t.Fatal("insertSignatureQuery() accepted an unknown table")
	}
	if _, err := selectSignatureQuery(Table(0)); err == nil {
		t.Fatal("selectSignatureQuery() accepted an unknown table")
	}
}
