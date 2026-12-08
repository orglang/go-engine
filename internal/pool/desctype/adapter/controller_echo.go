package adapter

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"

	"github.com/labstack/echo/v5"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	"orglang/go-engine/internal/adt/typevar"
	"orglang/go-engine/internal/adt/uniqsym"
	webapi "orglang/go-engine/internal/app/web/api"
	desctype "orglang/go-engine/internal/pool/desctype/core"
)

type GeneratedController interface {
	CreatePoolDescription(*echo.Context) error
	CreatePoolTypeDeclaration(*echo.Context, string, webapi.CreatePoolTypeDeclarationParams) error
	CreatePoolTypeDefinition(*echo.Context, string, webapi.CreatePoolTypeDefinitionParams) error
	GetPoolTypeDeclaration(*echo.Context, string) error
	GetPoolTypeDefinition(*echo.Context, string, webapi.GetPoolTypeDefinitionParams) error
	ModifyPoolTypeDefinition(*echo.Context, string, webapi.ModifyPoolTypeDefinitionParams) error
}

type controllerEcho struct {
	api desctype.API
	log *slog.Logger
}

var _ GeneratedController = (*controllerEcho)(nil)

func newControllerEcho(api desctype.API, log *slog.Logger) *controllerEcho {
	name := slog.String("name", reflect.TypeFor[controllerEcho]().Name())
	return &controllerEcho{api: api, log: log.With(name)}
}

func (h *controllerEcho) CreatePoolDescription(c *echo.Context) error {
	var dto webapi.PoolCreateDescriptionRequest
	if err := c.Bind(&dto); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := dto.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	ns, err := uniqsym.ConvertFromString(dto.DescNs)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	ref, err := h.api.CreateDesc(c.Request().Context(), ns)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, webapi.PoolCreateDescriptionResponse{DescRef: descRefToGenerated(ref)})
}

func (h *controllerEcho) CreatePoolTypeDeclaration(c *echo.Context, descIDText string, params webapi.CreatePoolTypeDeclarationParams) error {
	descID, err := identity.ConvertFromString(descIDText)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := params.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	var dto webapi.PoolCreateTypeDeclarationRequest
	if err := c.Bind(&dto); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := dto.Spec.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	sig, err := poolSigSpecFromGenerated(dto.Spec)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	ref, err := h.api.CreateDec(c.Request().Context(), descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, sig)
	if err != nil {
		return typeOperationError(err)
	}
	return c.JSON(http.StatusCreated, webapi.PoolCreateTypeDeclarationResponse{TypeId: identity.ConvertToString(ref.TypeID), DescRef: descRefToGenerated(ref.RootRef)})
}

func (h *controllerEcho) CreatePoolTypeDefinition(c *echo.Context, descIDText string, params webapi.CreatePoolTypeDefinitionParams) error {
	descID, err := identity.ConvertFromString(descIDText)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := params.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	var dto webapi.PoolCreateTypeDefinitionRequest
	if err := c.Bind(&dto); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := dto.Spec.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	name, err := symbol.ConvertFromString(dto.Spec.TypeName)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	expr, err := poolTypeExprFromGenerated(dto.Spec.Expr)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	ref, err := h.api.CreateDef(c.Request().Context(), descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, desctype.DefSpec{TypeName: name, TypeExpr: expr})
	if err != nil {
		return typeOperationError(err)
	}
	return c.JSON(http.StatusCreated, webapi.PoolCreateTypeDefinitionResponse{TypeId: identity.ConvertToString(ref.TypeID), DescRef: descRefToGenerated(ref.RootRef)})
}

func (h *controllerEcho) ModifyPoolTypeDefinition(c *echo.Context, idText string, params webapi.ModifyPoolTypeDefinitionParams) error {
	id, err := identity.ConvertFromString(idText)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := params.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	var dto webapi.PoolTypeModifyTypeDefinitionRequest
	if err := c.Bind(&dto); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := dto.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	expr, err := poolTypeExprFromGenerated(dto.Expr)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	current, err := h.api.RetrieveDefByID(c.Request().Context(), id)
	if err != nil {
		return typeOperationError(err)
	}
	snap, err := h.api.ModifyDef(c.Request().Context(), descroot.RootRef{DescID: current.DescID, DescRN: seqnum.ADT(params.Rn)}, id, expr)
	if err != nil {
		return typeOperationError(err)
	}
	return c.JSON(http.StatusOK, webapi.PoolTypeDefSnap{TypeId: identity.ConvertToString(snap.TypeID), DescRef: descRefToGenerated(snap.RootRef), Expr: poolTypeExprToGenerated(snap.TypeExpr)})
}

func (h *controllerEcho) GetPoolTypeDeclaration(c *echo.Context, idText string) error {
	id, err := identity.ConvertFromString(idText)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	snap, err := h.api.RetrieveDecSnapByID(c.Request().Context(), id)
	if err != nil {
		return typeOperationError(err)
	}
	return c.JSON(http.StatusOK, webapi.PoolTypeDecSnap{TypeId: identity.ConvertToString(snap.TypeID), DescRef: descRefToGenerated(snap.RootRef), SigCk: contkey.ConvertToInt(snap.SigCK), Spec: poolSigSpecToGenerated(snap.Sig)})
}

func (h *controllerEcho) GetPoolTypeDefinition(c *echo.Context, idText string, _ webapi.GetPoolTypeDefinitionParams) error {
	id, err := identity.ConvertFromString(idText)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	snap, err := h.api.RetrieveDefSnapByID(c.Request().Context(), id)
	if err != nil {
		return typeOperationError(err)
	}
	return c.JSON(http.StatusOK, webapi.PoolTypeDefSnap{TypeId: identity.ConvertToString(snap.TypeID), DescRef: descRefToGenerated(snap.RootRef), Expr: poolTypeExprToGenerated(snap.TypeExpr)})
}

func poolSigSpecFromGenerated(dto webapi.PoolTypeSigSpec) (typesig.SigSpec, error) {
	name, err := symbol.ConvertFromString(dto.TypeName)
	if err != nil {
		return typesig.SigSpec{}, err
	}
	vars := make([]typevar.VarSpec, len(dto.Vars))
	for i, v := range dto.Vars {
		n, e := symbol.ConvertFromString(v.Name)
		if e != nil {
			return typesig.SigSpec{}, e
		}
		vars[i] = typevar.VarSpec{Name: n}
	}
	return typesig.SigSpec{TypeName: name, Vars: vars}, nil
}
func poolSigSpecToGenerated(sig typesig.SigRec) webapi.PoolTypeSigSpec {
	vars := make([]webapi.AnyTypeVarSpec, len(sig.Vars))
	for i, v := range sig.Vars {
		vars[i] = webapi.AnyTypeVarSpec{Name: symbol.ConvertToString(v.Name)}
	}
	return webapi.PoolTypeSigSpec{TypeName: symbol.ConvertToString(sig.TypeName), Vars: vars}
}
func descRefToGenerated(ref descroot.RootRef) webapi.AnyDescRootRef {
	return webapi.AnyDescRootRef{DescId: identity.ConvertToString(ref.DescID), DescRn: seqnum.ConvertToInt(ref.DescRN)}
}
func typeOperationError(err error) error {
	switch {
	case errors.Is(err, descroot.ErrConcurrentModification), errors.Is(err, desctype.ErrAlreadyExists), errors.Is(err, desctype.ErrDefAlreadyExists), errors.Is(err, desctype.ErrDefConcurrentModification):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, descroot.ErrDoesNotExist), errors.Is(err, desctype.ErrTypeMissing), errors.Is(err, desctype.ErrDecMissing), errors.Is(err, desctype.ErrDefMissing):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	default:
		return err
	}
}
func poolTypeExprFromGenerated(dto webapi.PoolTypeExprSpec) (desctype.ExprSpec, error) {
	kind, err := dto.Discriminator()
	if err != nil {
		return nil, fmt.Errorf("read pool type expression kind: %w", err)
	}
	switch kind {
	case "one":
		return desctype.OneSpec{}, nil
	case "link":
		v, e := dto.AsPoolTypeLinkSpec()
		if e != nil {
			return nil, e
		}
		qn, e := uniqsym.ConvertFromString(v.Link.TypeQn)
		if e != nil {
			return nil, e
		}
		return desctype.LinkSpec{TypeQN: qn}, nil
	case "plus":
		v, e := dto.AsPoolTypePlusSpec()
		if e != nil {
			return nil, e
		}
		qns, e := poolTypeQNsFromGenerated(v.ProcQns)
		if e != nil {
			return nil, e
		}
		cont, e := poolTypeExprFromGenerated(v.ContExpr)
		if e != nil {
			return nil, e
		}
		return desctype.PlusSpec{ProcQNs: qns, ContExpr: cont}, nil
	case "with":
		v, e := dto.AsPoolTypeWithSpec()
		if e != nil {
			return nil, e
		}
		qns, e := poolTypeQNsFromGenerated(v.ProcQns)
		if e != nil {
			return nil, e
		}
		cont, e := poolTypeExprFromGenerated(v.ContExpr)
		if e != nil {
			return nil, e
		}
		return desctype.WithSpec{ProcQNs: qns, ContExpr: cont}, nil
	case "up":
		v, e := dto.AsPoolTypeUpSpec()
		if e != nil {
			return nil, e
		}
		cont, e := poolTypeExprFromGenerated(v.ContExpr)
		if e != nil {
			return nil, e
		}
		return desctype.UpSpec{ContExpr: cont}, nil
	case "down":
		v, e := dto.AsPoolTypeDownSpec()
		if e != nil {
			return nil, e
		}
		cont, e := poolTypeExprFromGenerated(v.ContExpr)
		if e != nil {
			return nil, e
		}
		return desctype.DownSpec{ContExpr: cont}, nil
	default:
		return nil, fmt.Errorf("unsupported pool type expression kind %q", kind)
	}
}
func poolTypeQNsFromGenerated(values []string) ([]uniqsym.ADT, error) {
	out := make([]uniqsym.ADT, len(values))
	for i, v := range values {
		q, e := uniqsym.ConvertFromString(v)
		if e != nil {
			return nil, e
		}
		out[i] = q
	}
	return out, nil
}
func poolTypeQNsToGenerated(values []uniqsym.ADT) []string { return uniqsym.ConvertToStrings(values) }
func poolTypeExprToGenerated(spec desctype.ExprSpec) webapi.PoolTypeExprSpec {
	var dto webapi.PoolTypeExprSpec
	switch v := spec.(type) {
	case desctype.OneSpec:
		_ = dto.FromPoolTypeOneSpec(webapi.PoolTypeOneSpec{})
	case desctype.LinkSpec:
		_ = dto.FromPoolTypeLinkSpec(webapi.PoolTypeLinkSpec{Link: webapi.AnyTypeLinkSpec{TypeQn: uniqsym.ConvertToString(v.TypeQN)}})
	case desctype.PlusSpec:
		_ = dto.FromPoolTypePlusSpec(webapi.PoolTypePlusSpec{ProcQns: poolTypeQNsToGenerated(v.ProcQNs), ContExpr: poolTypeExprToGenerated(v.ContExpr)})
	case desctype.WithSpec:
		_ = dto.FromPoolTypeWithSpec(webapi.PoolTypeWithSpec{ProcQns: poolTypeQNsToGenerated(v.ProcQNs), ContExpr: poolTypeExprToGenerated(v.ContExpr)})
	case desctype.UpSpec:
		_ = dto.FromPoolTypeUpSpec(webapi.PoolTypeUpSpec{ContExpr: poolTypeExprToGenerated(v.ContExpr)})
	case desctype.DownSpec:
		_ = dto.FromPoolTypeDownSpec(webapi.PoolTypeDownSpec{ContExpr: poolTypeExprToGenerated(v.ContExpr)})
	default:
		panic(desctype.ErrSpecTypeUnexpected(spec))
	}
	return dto
}
