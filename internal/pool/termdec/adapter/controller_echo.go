package adapter

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	webapi "orglang/go-engine/internal/app/web/api"
	"orglang/go-engine/internal/pool/termdec/core"
)

type GeneratedController interface {
	CreatePoolTermDeclaration(*echo.Context, string, webapi.CreatePoolTermDeclarationParams) error
}

type controllerEcho struct {
	api core.API
}

var _ GeneratedController = (*controllerEcho)(nil)

func newControllerEcho(api core.API) *controllerEcho {
	return &controllerEcho{api: api}
}

func (h *controllerEcho) CreatePoolTermDeclaration(c *echo.Context, descIDValue string, params webapi.CreatePoolTermDeclarationParams) error {
	descID, err := identity.ConvertFromString(descIDValue)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := params.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	revision := params.Rn

	var dto webapi.PoolCreateTermDeclarationRequest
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
	liabVar, err := termVarFromGenerated(dto.LiabVar)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	assetVars := make([]termvar.VarSpec, len(dto.AssetVars))
	for i, variable := range dto.AssetVars {
		assetVars[i], err = termVarFromGenerated(variable)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}
	}

	descRef := descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(revision)}
	termID, descRef, err := h.api.Create(c.Request().Context(), descRef, termsig.SigSpec{
		TermName: termName, LiabVar: liabVar, AssetVars: assetVars,
	})
	switch {
	case errors.Is(err, descroot.ErrConcurrentModification):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, descroot.ErrDoesNotExist):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	case errors.Is(err, core.ErrAlreadyExists):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case err != nil:
		return err
	}
	return c.JSON(http.StatusCreated, webapi.PoolCreateTermDeclarationResponse{
		TermId: identity.ConvertToString(termID),
		DescRef: webapi.AnyDescRootRef{
			DescId: identity.ConvertToString(descRef.DescID),
			DescRn: seqnum.ConvertToInt(descRef.DescRN),
		},
	})
}

func termVarFromGenerated(dto webapi.AnyTermVarSpec) (termvar.VarSpec, error) {
	channel, err := symbol.ConvertFromString(dto.CommPh)
	if err != nil {
		return termvar.VarSpec{}, err
	}
	typeQN, err := uniqsym.ConvertFromString(dto.TypeQn)
	if err != nil {
		return termvar.VarSpec{}, err
	}
	return termvar.VarSpec{ChnlPH: channel, TypeQN: typeQN}, nil
}
