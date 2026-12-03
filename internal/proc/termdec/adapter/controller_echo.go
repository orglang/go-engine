package adapter

import (
	"errors"
	"log/slog"
	"net/http"
	"reflect"

	"github.com/labstack/echo/v5"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/termvar"
	webapi "orglang/go-engine/internal/app/web/api"
	termdec "orglang/go-engine/internal/proc/termdec/core"
)

type GeneratedController interface {
	CreateProcessTermDeclaration(*echo.Context, string, webapi.CreateProcessTermDeclarationParams) error
	GetProcessDeclaration(*echo.Context, string, webapi.GetProcessDeclarationParams) error
}

type Controller struct {
	api termdec.API
	log *slog.Logger
}

func NewControllerEcho(api termdec.API, l *slog.Logger) *Controller {
	name := slog.String("name", reflect.TypeFor[Controller]().Name())
	return &Controller{api: api, log: l.With(name)}
}

func (h *Controller) GetProcessDeclaration(c *echo.Context, id string, _ webapi.GetProcessDeclarationParams) error {
	termID, err := identity.ConvertFromString(id)
	if err != nil {
		h.log.Error("conversion failed", slog.Any("id", id), slog.Any("err", err))
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	snap, err := h.api.RetrieveSnap(c.Request().Context(), termID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, DecSnapToGenerated(snap))
}

func (h *Controller) CreateProcessTermDeclaration(c *echo.Context, descIDValue string, params webapi.CreateProcessTermDeclarationParams) error {
	descID, err := identity.ConvertFromString(descIDValue)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := params.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	revision := params.Rn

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
	liabVar, err := TermVarFromGenerated(dto.LiabVar)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	assetVars := make([]termvar.VarSpec, len(dto.AssetVars))
	for i, variable := range dto.AssetVars {
		assetVars[i], err = TermVarFromGenerated(variable)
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
	case errors.Is(err, termdec.ErrAlreadyExists):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case err != nil:
		return err
	}
	return c.JSON(http.StatusCreated, webapi.ProcCreateTermDeclarationResponse{
		TermId: identity.ConvertToString(termID),
		DescRef: webapi.AnyDescRootRef{
			DescId: identity.ConvertToString(descRef.DescID),
			DescRn: seqnum.ConvertToInt(descRef.DescRN),
		},
	})
}
