package db

import "testing"

func TestStoragePropsValidate(t *testing.T) {
	tests := []struct {
		name    string
		dto     storageProps
		wantErr bool
	}{
		{name: "empty", wantErr: true},
		{
			name: "valid",
			dto: storageProps{
				Protocol: protoProps{
					Mode:     postgresMode,
					Postgres: postgresProps{URL: "postgres://localhost/db"},
				},
				Driver: driverProps{
					Mode: pgxMode,
					Pgx:  pgxProps{MaxConns: 4},
				},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.dto.Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestProtoPropsValidate(t *testing.T) {
	tests := []struct {
		name    string
		dto     protoProps
		wantErr bool
	}{
		{name: "missing mode", wantErr: true},
		{name: "unsupported mode", dto: protoProps{Mode: "mysql"}, wantErr: true},
		{name: "missing postgres settings", dto: protoProps{Mode: postgresMode}, wantErr: true},
		{name: "valid", dto: protoProps{Mode: postgresMode, Postgres: postgresProps{URL: "postgres://localhost/db"}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.dto.Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestDriverPropsValidate(t *testing.T) {
	tests := []struct {
		name    string
		dto     driverProps
		wantErr bool
	}{
		{name: "missing mode", wantErr: true},
		{name: "unsupported mode", dto: driverProps{Mode: "database/sql"}, wantErr: true},
		{name: "valid", dto: driverProps{Mode: pgxMode, Pgx: pgxProps{MaxConns: 4}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.dto.Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}
