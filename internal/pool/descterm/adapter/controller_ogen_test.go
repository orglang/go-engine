package adapter

import (
	"testing"

	webapi "orglang/go-engine/internal/app/web/api"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
)

func TestDecodePoolTermRequest(t *testing.T) {
	req := &ogenapi.PoolCreateTermDeclarationRequest{
		TermName: "transfer",
		LiabVar: ogenapi.AnyTermVarSpec{
			CommPh: "liability",
			TypeQn: "acme.currency",
		},
		AssetVars: []ogenapi.AnyTermVarSpec{{
			CommPh: "asset",
			TypeQn: "acme.currency",
		}},
	}

	got, err := decodePoolTermRequest[webapi.PoolCreateTermDeclarationRequest](req)
	if err != nil {
		t.Fatalf("decode Ogen request: %v", err)
	}
	if got.TermName != "transfer" {
		t.Fatalf("unexpected term name: %q", got.TermName)
	}
	if got.LiabVar.CommPh != "liability" || got.LiabVar.TypeQn != "acme.currency" {
		t.Fatalf("unexpected liability variable: %#v", got.LiabVar)
	}
	if len(got.AssetVars) != 1 || got.AssetVars[0].CommPh != "asset" {
		t.Fatalf("unexpected asset variables: %#v", got.AssetVars)
	}
}

func TestEncodePoolTermResponse(t *testing.T) {
	dto := webapi.PoolCreateTermDeclarationResponse{
		TermId: "term-id",
		DescRef: webapi.AnyDescRootRef{DescId: "description-id", DescRn: 4},
	}

	got, err := encodePoolTermResponse[ogenapi.PoolCreateTermDeclarationResponse](dto)
	if err != nil {
		t.Fatalf("encode Ogen response: %v", err)
	}
	if string(got.TermID) != "term-id" {
		t.Fatalf("unexpected term identity: %q", got.TermID)
	}
	if string(got.DescRef.DescID) != "description-id" || int64(got.DescRef.DescRn) != 4 {
		t.Fatalf("unexpected description reference: %#v", got.DescRef)
	}
}
