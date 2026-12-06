package adapter

import (
	"testing"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	webapi "orglang/go-engine/internal/app/web/api"
)

func TestDecodeOgenRequest(t *testing.T) {
	req := &ogenapi.PoolCreateDescriptionRequest{DescNs: ogenapi.AnyUniqsym("acme.pool")}

	got, err := decodeOgenRequest[webapi.PoolCreateDescriptionRequest](req)
	if err != nil {
		t.Fatalf("decode Ogen request: %v", err)
	}
	if got.DescNs != "acme.pool" {
		t.Fatalf("unexpected description namespace: %q", got.DescNs)
	}
	if err := got.Validate(); err != nil {
		t.Fatalf("validate decoded request: %v", err)
	}
}

func TestEncodeOgenResponse(t *testing.T) {
	dto := webapi.PoolCreateDescriptionResponse{
		DescRef: webapi.AnyDescRootRef{DescId: "description-id", DescRn: 3},
	}

	got, err := encodeOgenResponse[ogenapi.PoolCreateDescriptionResponse](dto)
	if err != nil {
		t.Fatalf("encode Ogen response: %v", err)
	}
	if string(got.DescRef.DescId) != "description-id" {
		t.Fatalf("unexpected description identity: %q", got.DescRef.DescId)
	}
	if int64(got.DescRef.DescRn) != 3 {
		t.Fatalf("unexpected description revision: %d", got.DescRef.DescRn)
	}
}
