package ws

import "testing"

func TestProtocolCSValidate(t *testing.T) {
	tests := []struct {
		name    string
		dto     protocolCS
		wantErr bool
	}{
		{name: "missing modes", wantErr: true},
		{name: "unsupported mode", dto: protocolCS{Modes: []protoModeCS{"websocket"}}, wantErr: true},
		{name: "missing http settings", dto: protocolCS{Modes: []protoModeCS{httpProto}}, wantErr: true},
		{name: "valid", dto: protocolCS{Modes: []protoModeCS{httpProto}, HTTP: httpCS{Port: 8080}}},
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

func TestHTTPCSValidate(t *testing.T) {
	tests := []struct {
		name    string
		port    int
		wantErr bool
	}{
		{name: "below minimum", port: MinPort - 1, wantErr: true},
		{name: "minimum", port: MinPort},
		{name: "maximum", port: MaxPort},
		{name: "above maximum", port: MaxPort + 1, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := (httpCS{Port: test.port}).Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestServerCSValidate(t *testing.T) {
	tests := []struct {
		name    string
		mode    serverModeCS
		wantErr bool
	}{
		{name: "missing mode", wantErr: true},
		{name: "unsupported mode", mode: "nethttp", wantErr: true},
		{name: "valid", mode: echoServer},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := (serverCS{Mode: test.mode}).Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}
