package adapter

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"slices"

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
	desctype "orglang/go-engine/internal/proc/desctype/core"
)

type GeneratedController interface {
	CreateProcDescription(*echo.Context) error
	CreateProcessTypeDeclaration(*echo.Context, string, webapi.CreateProcessTypeDeclarationParams) error
	CreateProcessTypeDefinition(*echo.Context, string, webapi.CreateProcessTypeDefinitionParams) error
	GetProcessTypeDeclaration(*echo.Context, string) error
	GetProcessTypeDefinition(*echo.Context, string, webapi.GetProcessTypeDefinitionParams) error
	ModifyProcessTypeDefinition(*echo.Context, string, webapi.ModifyProcessTypeDefinitionParams) error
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
func (h *controllerEcho) CreateProcDescription(c *echo.Context) error {
	var dto webapi.ProcCreateDescriptionRequest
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
	ref, err := h.api.CreateDescription(c.Request().Context(), ns)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, webapi.ProcCreateDescriptionResponse{DescRef: descRefToGenerated(ref)})
}
func (h *controllerEcho) CreateProcessTypeDeclaration(c *echo.Context, descIDText string, params webapi.CreateProcessTypeDeclarationParams) error {
	descID, err := identity.ConvertFromString(descIDText)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := params.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	var dto webapi.ProcCreateTypeDeclarationRequest
	if err := c.Bind(&dto); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := dto.Spec.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	sig, err := procSigSpecFromGenerated(dto.Spec)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	ref, err := h.api.CreateDec(c.Request().Context(), descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, sig)
	if err != nil {
		return typeOperationError(err)
	}
	return c.JSON(http.StatusCreated, webapi.ProcCreateTypeDeclarationResponse{TypeId: identity.ConvertToString(ref.TypeID), DescRef: descRefToGenerated(ref.RootRef)})
}
func (h *controllerEcho) CreateProcessTypeDefinition(c *echo.Context, descIDText string, params webapi.CreateProcessTypeDefinitionParams) error {
	descID, err := identity.ConvertFromString(descIDText)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := params.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	var dto webapi.ProcCreateTypeDefinitionRequest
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
	expr, err := exprSpecFromGenerated(dto.Spec.TypeExpr)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	ref, err := h.api.CreateDef(c.Request().Context(), descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(params.Rn)}, desctype.DefSpec{TypeName: name, TypeExpr: expr})
	if err != nil {
		return typeOperationError(err)
	}
	return c.JSON(http.StatusCreated, webapi.ProcCreateTypeDefinitionResponse{TypeId: identity.ConvertToString(ref.TypeID), DescRef: descRefToGenerated(ref.RootRef)})
}
func (h *controllerEcho) ModifyProcessTypeDefinition(c *echo.Context, idText string, params webapi.ModifyProcessTypeDefinitionParams) error {
	id, err := identity.ConvertFromString(idText)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := params.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	var dto webapi.ProcTypeModifyTypeDefinitionRequest
	if err := c.Bind(&dto); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := dto.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	expr, err := exprSpecFromGenerated(dto.TypeExpr)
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
	spec := webapi.ProcTypeDefSpec{TypeName: symbol.ConvertToString(snap.TypeQN.Sym()), TypeExpr: exprSpecToGenerated(snap.TypeExpr)}
	return c.JSON(http.StatusOK, webapi.ProcTypeDefSnap{TypeId: identity.ConvertToString(snap.TypeID), DescRef: descRefToGenerated(snap.RootRef), Spec: spec})
}
func (h *controllerEcho) GetProcessTypeDeclaration(c *echo.Context, idText string) error {
	id, err := identity.ConvertFromString(idText)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	snap, err := h.api.RetrieveDecSnapByID(c.Request().Context(), id)
	if err != nil {
		return typeOperationError(err)
	}
	return c.JSON(http.StatusOK, webapi.ProcTypeDecSnap{TypeId: identity.ConvertToString(snap.TypeID), DescRef: descRefToGenerated(snap.RootRef), SigCk: contkey.ConvertToInt(snap.SigCK), Spec: procSigSpecToGenerated(snap.Sig)})
}
func (h *controllerEcho) GetProcessTypeDefinition(c *echo.Context, idText string, _ webapi.GetProcessTypeDefinitionParams) error {
	id, err := identity.ConvertFromString(idText)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	snap, err := h.api.RetrieveDefSnapByID(c.Request().Context(), id)
	if err != nil {
		return typeOperationError(err)
	}
	spec := webapi.ProcTypeDefSpec{TypeName: symbol.ConvertToString(snap.TypeQN.Sym()), TypeExpr: exprSpecToGenerated(snap.TypeExpr)}
	return c.JSON(http.StatusOK, webapi.ProcTypeDefSnap{TypeId: identity.ConvertToString(snap.TypeID), DescRef: descRefToGenerated(snap.RootRef), Spec: spec})
}
func procSigSpecFromGenerated(dto webapi.ProcTypeSigSpec) (typesig.SigSpec, error) {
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
func procSigSpecToGenerated(sig typesig.SigRec) webapi.ProcTypeSigSpec {
	vars := make([]webapi.AnyTypeVarSpec, len(sig.Vars))
	for i, v := range sig.Vars {
		vars[i] = webapi.AnyTypeVarSpec{Name: symbol.ConvertToString(v.Name)}
	}
	return webapi.ProcTypeSigSpec{TypeName: symbol.ConvertToString(sig.TypeName), Vars: vars}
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

// Expression DTO conversion is shared by the process Type Definition endpoints.
func exprSpecFromGenerated(dto webapi.ProcTypeExprSpec) (desctype.ExprSpec, error) {
	kind, err := dto.Discriminator()
	if err != nil {
		return nil, err
	}
	switch kind {
	case "one":
		return desctype.OneSpec{}, nil
	case "link":
		v, err := dto.AsProcTypeLinkSpec()
		if err != nil {
			return nil, err
		}
		qn, err := uniqsym.ConvertFromString(v.Link.TypeQn)
		if err != nil {
			return nil, err
		}
		return desctype.LinkSpec{TypeQN: qn}, nil
	case "tensor":
		v, err := dto.AsProcTypeTensorSpec()
		if err != nil {
			return nil, err
		}
		val, err := exprSpecFromGenerated(v.ValExpr)
		if err != nil {
			return nil, err
		}
		cont, err := exprSpecFromGenerated(v.ContExpr)
		if err != nil {
			return nil, err
		}
		return desctype.TensorSpec{Val: val, Cont: cont}, nil
	case "lolli":
		v, err := dto.AsProcTypeLolliSpec()
		if err != nil {
			return nil, err
		}
		val, err := exprSpecFromGenerated(v.ValExpr)
		if err != nil {
			return nil, err
		}
		cont, err := exprSpecFromGenerated(v.ContExpr)
		if err != nil {
			return nil, err
		}
		return desctype.LolliSpec{Val: val, Cont: cont}, nil
	case "plus":
		v, err := dto.AsProcTypePlusSpec()
		if err != nil {
			return nil, err
		}
		choices, err := exprChoicesFromGenerated(v.Choices)
		if err != nil {
			return nil, err
		}
		return desctype.PlusSpec{Choices: choices}, nil
	case "with":
		v, err := dto.AsProcTypeWithSpec()
		if err != nil {
			return nil, err
		}
		choices, err := exprChoicesFromGenerated(v.Choices)
		if err != nil {
			return nil, err
		}
		return desctype.WithSpec{Choices: choices}, nil
	case "up":
		v, err := dto.AsProcTypeUpSpec()
		if err != nil {
			return nil, err
		}
		cont, err := exprSpecFromGenerated(v.ContExpr)
		if err != nil {
			return nil, err
		}
		return desctype.UpSpec{Cont: cont}, nil
	case "down":
		v, err := dto.AsProcTypeDownSpec()
		if err != nil {
			return nil, err
		}
		cont, err := exprSpecFromGenerated(v.ContExpr)
		if err != nil {
			return nil, err
		}
		return desctype.DownSpec{Cont: cont}, nil
	default:
		return nil, fmt.Errorf("unsupported process type expression kind %q", kind)
	}
}

func exprChoicesFromGenerated(values map[string]webapi.ProcTypeExprSpec) (map[uniqsym.ADT]desctype.ExprSpec, error) {
	labels := make([]string, 0, len(values))
	for label := range values {
		labels = append(labels, label)
	}
	slices.Sort(labels)

	choices := make(map[uniqsym.ADT]desctype.ExprSpec, len(values))
	for _, labelText := range labels {
		label, err := uniqsym.ConvertFromString(labelText)
		if err != nil {
			return nil, err
		}
		cont, err := exprSpecFromGenerated(values[labelText])
		if err != nil {
			return nil, err
		}
		choices[label] = cont
	}
	return choices, nil
}

func exprChoicesToGenerated(values map[uniqsym.ADT]desctype.ExprSpec) map[string]webapi.ProcTypeExprSpec {
	choices := make(map[string]webapi.ProcTypeExprSpec, len(values))
	for label, cont := range values {
		choices[uniqsym.ConvertToString(label)] = exprSpecToGenerated(cont)
	}
	return choices
}

func exprSpecToGenerated(spec desctype.ExprSpec) webapi.ProcTypeExprSpec {
	var dto webapi.ProcTypeExprSpec
	switch spec := spec.(type) {
	case desctype.OneSpec:
		_ = dto.FromProcTypeOneSpec(webapi.ProcTypeOneSpec{})
	case desctype.LinkSpec:
		_ = dto.FromProcTypeLinkSpec(webapi.ProcTypeLinkSpec{
			Link: webapi.AnyTypeLinkSpec{TypeQn: uniqsym.ConvertToString(spec.TypeQN)},
		})
	case desctype.TensorSpec:
		_ = dto.FromProcTypeTensorSpec(webapi.ProcTypeTensorSpec{
			ValExpr:  exprSpecToGenerated(spec.Val),
			ContExpr: exprSpecToGenerated(spec.Cont),
		})
	case desctype.LolliSpec:
		_ = dto.FromProcTypeLolliSpec(webapi.ProcTypeLolliSpec{
			ValExpr:  exprSpecToGenerated(spec.Val),
			ContExpr: exprSpecToGenerated(spec.Cont),
		})
	case desctype.PlusSpec:
		choices := exprChoicesToGenerated(spec.Choices)
		_ = dto.FromProcTypePlusSpec(webapi.ProcTypePlusSpec{Choices: choices})
	case desctype.WithSpec:
		choices := exprChoicesToGenerated(spec.Choices)
		_ = dto.FromProcTypeWithSpec(webapi.ProcTypeWithSpec{Choices: choices})
	case desctype.UpSpec:
		_ = dto.FromProcTypeUpSpec(webapi.ProcTypeUpSpec{
			ContExpr: exprSpecToGenerated(spec.Cont),
		})
	case desctype.DownSpec:
		_ = dto.FromProcTypeDownSpec(webapi.ProcTypeDownSpec{
			ContExpr: exprSpecToGenerated(spec.Cont),
		})
	default:
		panic(desctype.ErrSpecTypeUnexpected(spec))
	}
	return dto
}
