package adapter

import (
	"errors"
	"log/slog"
	"net/http"
	"reflect"

	"github.com/labstack/echo/v5"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/qualsym"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/termvar"
	webapi "orglang/go-engine/internal/app/web/api"
	"orglang/go-engine/internal/proc/descterm/core"
)

type GeneratedController interface {
	CreateProcessTermDeclaration(*echo.Context, string, webapi.CreateProcessTermDeclarationParams) error
	GetProcessDeclaration(*echo.Context, string, webapi.GetProcessDeclarationParams) error
	GetProcessDefinition(*echo.Context, string, webapi.GetProcessDefinitionParams) error
	CreateProcessTermDefinition(*echo.Context, string, webapi.CreateProcessTermDefinitionParams) error
}

type controllerEcho struct {
	api core.API
	log *slog.Logger
}

func newControllerEcho(api core.API, log *slog.Logger) *controllerEcho {
	name := slog.String("name", reflect.TypeFor[controllerEcho]().Name())
	return &controllerEcho{api: api, log: log.With(name)}
}

func (h *controllerEcho) CreateProcessTermDeclaration(c *echo.Context, descIDValue string, params webapi.CreateProcessTermDeclarationParams) error {
	descID, err := identity.ConvertFromString(descIDValue)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := params.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	var dto webapi.ProcCreateTermDeclarationRequest
	if err := c.Bind(&dto); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := dto.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	termName, err := symbol.ConvertFromString(dto.TermName)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	liab, err := termVarFromGenerated(dto.LiabVar)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	assets := make([]termvar.VarSpec, len(dto.AssetVars))
	for i, v := range dto.AssetVars {
		assets[i], err = termVarFromGenerated(v)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}
	}
	ref := descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(params.Rn)}
	termRef, err := h.api.CreateDec(c.Request().Context(), ref, termsig.SigSpec{TermName: termName, LiabVar: liab, AssetVars: assets})
	switch {
	case errors.Is(err, descroot.ErrConcurrentModification):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, descimp.ErrDoesNotExist):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, descroot.ErrDoesNotExist):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	case errors.Is(err, core.ErrAlreadyExists):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case err != nil:
		h.log.Error("process Term Declaration creation failed", slog.Any("error", err))
		return err
	}
	return c.JSON(http.StatusCreated, webapi.ProcCreateTermDeclarationResponse{TermId: identity.ConvertToString(termRef.TermID), DescRef: webapi.AnyDescRootRef{DescId: identity.ConvertToString(termRef.DescID), DescRn: seqnum.ConvertToInt(termRef.DescRN)}})
}

func (h *controllerEcho) GetProcessDeclaration(c *echo.Context, id string, _ webapi.GetProcessDeclarationParams) error {
	termID, err := identity.ConvertFromString(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	dec, err := h.api.RetrieveDecByID(c.Request().Context(), termID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, webapi.AnyDescRootRef{DescId: identity.ConvertToString(dec.DescID), DescRn: seqnum.ConvertToInt(dec.DescRN)})
}

func (h *controllerEcho) GetProcessDefinition(c *echo.Context, id string, _ webapi.GetProcessDefinitionParams) error {
	termID, err := identity.ConvertFromString(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	spec, err := h.api.RetrieveDefSpecByID(c.Request().Context(), termID)
	if err != nil {
		if errors.Is(err, core.ErrDefMissing) || errors.Is(err, core.ErrTermMissing) {
			return echo.NewHTTPError(http.StatusNotFound, err.Error())
		}
		return err
	}
	dto, err := DefinitionToGenerated(spec)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, dto)
}

func (h *controllerEcho) CreateProcessTermDefinition(c *echo.Context, descID string, params webapi.CreateProcessTermDefinitionParams) error {
	descIdentity, err := identity.ConvertFromString(descID)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if params.Rn < 1 {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid description revision")
	}
	var dto webapi.ProcCreateTermDefinitionRequest
	if err := c.Bind(&dto); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	termName, err := symbol.ConvertFromString(dto.TermName)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	spec, err := DefinitionSpecFromGenerated(dto.Spec)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	termRef, err := h.api.CreateDef(c.Request().Context(), descroot.RootRef{DescID: descIdentity, DescRN: seqnum.ADT(params.Rn)}, core.DefSpec{TermName: termName, TermExpr: spec})
	switch {
	case errors.Is(err, descroot.ErrConcurrentModification):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, core.ErrDefAlreadyExists):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, descroot.ErrDoesNotExist), errors.Is(err, core.ErrTermMissing):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	case err != nil:
		return err
	}
	return c.JSON(http.StatusCreated, webapi.ProcCreateTermDefinitionResponse{TermId: identity.ConvertToString(termRef.TermID), DescRef: webapi.AnyDescRootRef{DescId: identity.ConvertToString(termRef.DescID), DescRn: seqnum.ConvertToInt(termRef.DescRN)}})
}

func termVarFromGenerated(dto webapi.AnyTermVarSpec) (termvar.VarSpec, error) {
	channel, err := symbol.ConvertFromString(dto.CommPh)
	if err != nil {
		return termvar.VarSpec{}, err
	}
	typeQN, err := qualsym.ConvertFromString(dto.TypeQn)
	if err != nil {
		return termvar.VarSpec{}, err
	}
	return termvar.VarSpec{ChnlPH: channel, TypeQN: typeQN}, nil
}
