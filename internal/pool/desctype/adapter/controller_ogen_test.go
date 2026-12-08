package adapter

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	desctype "orglang/go-engine/internal/pool/desctype/core"
)

type poolTypeAPISpy struct {
	desctype.API
	createdNamespace uniqsym.ADT
	createdSignature typesig.SigSpec
	createdTypeRef   desctype.TypeRef
	definitionSnap   desctype.DefSnap
}

func (s *poolTypeAPISpy) CreateDesc(_ context.Context, namespace uniqsym.ADT) (descroot.RootRef, error) {
	s.createdNamespace = namespace
	return s.createdTypeRef.RootRef, nil
}

func (s *poolTypeAPISpy) CreateDec(_ context.Context, ref descroot.RootRef, spec typesig.SigSpec) (desctype.TypeRef, error) {
	s.createdSignature = spec
	s.createdTypeRef.RootRef = ref
	return s.createdTypeRef, nil
}

func (s *poolTypeAPISpy) RetrieveDefSnapByID(context.Context, identity.ADT) (desctype.DefSnap, error) {
	return s.definitionSnap, nil
}

func newPoolTypeController(api desctype.API) *controllerOgen {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return newControllerOgen(api, logger)
}

func TestOgenTypeSigToCore(t *testing.T) {
	got, err := OgenTypeSigToCore(ogenapi.PoolTypeSigSpec{
		TypeName: ogenapi.AnySymbol("Currency"),
		Vars: []ogenapi.AnyTypeVarSpec{
			{Name: ogenapi.AnySymbol("Amount")},
		},
	})
	if err != nil {
		t.Fatalf("convert Ogen type signature: %v", err)
	}
	if string(got.TypeName) != "Currency" {
		t.Fatalf("unexpected type name: %q", got.TypeName)
	}
	if len(got.Vars) != 1 || string(got.Vars[0].Name) != "Amount" {
		t.Fatalf("unexpected type variables: %#v", got.Vars)
	}
}

func TestControllerOgenCreatePoolDescriptionUsesOgenDTO(t *testing.T) {
	api := &poolTypeAPISpy{createdTypeRef: desctype.TypeRef{RootRef: descroot.RootRef{DescID: identity.New(), DescRN: seqnum.ADT(1)}}}
	handler := newPoolTypeController(api)

	got, err := handler.CreatePoolDescription(context.Background(), &ogenapi.PoolCreateDescriptionRequest{
		DescNs: ogenapi.AnyUniqsym("acme.finance"),
	})
	if err != nil {
		t.Fatalf("CreatePoolDescription() error = %v", err)
	}
	if uniqsym.ConvertToString(api.createdNamespace) != "acme.finance" {
		t.Fatalf("CreateDesc() namespace = %q", uniqsym.ConvertToString(api.createdNamespace))
	}
	if got.DescRef.DescID != ogenapi.AnyIdentity(identity.ConvertToString(api.createdTypeRef.DescID)) {
		t.Fatalf("unexpected description reference: %#v", got.DescRef)
	}
}

func TestControllerOgenCreatePoolTypeDeclarationUsesOgenDTO(t *testing.T) {
	descID := identity.New()
	typeID := identity.New()
	rootRef := descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(4)}
	api := &poolTypeAPISpy{createdTypeRef: desctype.TypeRef{RootRef: rootRef, TypeID: typeID}}
	handler := newPoolTypeController(api)

	got, err := handler.CreatePoolTypeDeclaration(context.Background(), &ogenapi.PoolCreateTypeDeclarationRequest{
		Spec: ogenapi.PoolTypeSigSpec{
			TypeName: ogenapi.AnySymbol("Currency"),
			Vars: []ogenapi.AnyTypeVarSpec{
				{Name: ogenapi.AnySymbol("Amount")},
			},
		},
	}, ogenapi.CreatePoolTypeDeclarationParams{
		DescId: ogenapi.AnyIdentity(identity.ConvertToString(descID)),
		Rn:     ogenapi.AnySeqnum(4),
	})
	if err != nil {
		t.Fatalf("CreatePoolTypeDeclaration() error = %v", err)
	}
	if string(api.createdSignature.TypeName) != "Currency" || len(api.createdSignature.Vars) != 1 || string(api.createdSignature.Vars[0].Name) != "Amount" {
		t.Fatalf("CreateDec() signature = %#v", api.createdSignature)
	}
	if got.TypeID != ogenapi.AnyIdentity(identity.ConvertToString(typeID)) || got.DescRef.DescRn != ogenapi.AnySeqnum(4) {
		t.Fatalf("unexpected declaration response: %#v", got)
	}
}

func TestControllerOgenGetPoolTypeDefinitionUsesOgenDTO(t *testing.T) {
	typeID := identity.New()
	rootRef := descroot.RootRef{DescID: identity.New(), DescRN: seqnum.ADT(7)}
	api := &poolTypeAPISpy{definitionSnap: desctype.DefSnap{
		DefRec: desctype.DefRec{
			TypeRef: desctype.TypeRef{RootRef: rootRef, TypeID: typeID},
		},
		TypeExpr: desctype.OneSpec{},
	}}
	handler := newPoolTypeController(api)

	got, err := handler.GetPoolTypeDefinition(context.Background(), ogenapi.GetPoolTypeDefinitionParams{
		ID: ogenapi.AnyIdentity(identity.ConvertToString(typeID)),
	})
	if err != nil {
		t.Fatalf("GetPoolTypeDefinition() error = %v", err)
	}
	if got.TypeID != ogenapi.AnyIdentity(identity.ConvertToString(typeID)) || got.DescRef.DescRn != ogenapi.AnySeqnum(7) {
		t.Fatalf("unexpected definition snapshot: %#v", got)
	}
	if got.Expr == nil || got.Expr.OneOf.Type != ogenapi.PoolTypeOneSpecPoolTypeExprSpecSum {
		t.Fatalf("unexpected definition expression: %#v", got.Expr)
	}
}

func TestControllerOgenRejectsNilRequests(t *testing.T) {
	handler := newPoolTypeController(nil)

	if _, err := handler.CreatePoolDescription(context.Background(), nil); err == nil {
		t.Fatal("CreatePoolDescription(nil) error = nil, want error")
	}
	if _, err := handler.CreatePoolTypeDeclaration(context.Background(), nil, ogenapi.CreatePoolTypeDeclarationParams{}); err == nil {
		t.Fatal("CreatePoolTypeDeclaration(nil) error = nil, want error")
	}
	if _, err := handler.CreatePoolTypeDefinition(context.Background(), nil, ogenapi.CreatePoolTypeDefinitionParams{}); err == nil {
		t.Fatal("CreatePoolTypeDefinition(nil) error = nil, want error")
	}
	if _, err := handler.ModifyPoolTypeDefinition(context.Background(), nil, ogenapi.ModifyPoolTypeDefinitionParams{}); err == nil {
		t.Fatal("ModifyPoolTypeDefinition(nil) error = nil, want error")
	}
}
