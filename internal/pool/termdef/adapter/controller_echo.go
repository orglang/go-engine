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
	webapi "orglang/go-engine/internal/app/web/api"
	termdef "orglang/go-engine/internal/pool/termdef/core"
)

type GeneratedController interface {
	GetPoolDefinition(*echo.Context, string, webapi.GetPoolDefinitionParams) error
	CreatePoolTermDefinition(*echo.Context, string, webapi.CreatePoolTermDefinitionParams) error
}

type controllerEcho struct {
	api termdef.API
	log *slog.Logger
}

var _ GeneratedController = (*controllerEcho)(nil)

func newControllerEcho(a termdef.API, l *slog.Logger) *controllerEcho {
	name := slog.String("name", reflect.TypeFor[controllerEcho]().Name())
	return &controllerEcho{api: a, log: l.With(name)}
}

func (h *controllerEcho) GetPoolDefinition(c *echo.Context, id string, _ webapi.GetPoolDefinitionParams) error {
	termID, err := identity.ConvertFromString(id)
	if err != nil {
		h.log.Error("conversion failed", slog.Any("id", id), slog.Any("err", err))
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	spec, err := h.api.RetrieveDefinition(c.Request().Context(), termID)
	if err != nil {
		switch {
		case errors.Is(err, termdef.ErrDefinitionMissing), errors.Is(err, termdef.ErrTermDoesNotExist):
			return echo.NewHTTPError(http.StatusNotFound, err.Error())
		default:
			return err
		}
	}
	dto, err := DefinitionToGenerated(spec)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, dto)
}

func (h *controllerEcho) CreatePoolTermDefinition(c *echo.Context, descID string, params webapi.CreatePoolTermDefinitionParams) error {
	descIdentity, err := identity.ConvertFromString(descID)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	revision := params.Rn
	if revision < 1 {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid description revision")
	}
	var dto webapi.PoolCreateTermDefinitionRequest
	if err := c.Bind(&dto); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	termID, err := identity.ConvertFromString(dto.TermId)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	spec, err := DefinitionSpecFromGenerated(dto.Spec)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	ref, err := h.api.CreateDefinition(c.Request().Context(), descroot.RootRef{DescID: descIdentity, DescRN: seqnum.ADT(revision)}, termID, spec)
	switch {
	case errors.Is(err, descroot.ErrConcurrentModification):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, termdef.ErrDefinitionAlreadyExists):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, descroot.ErrDoesNotExist), errors.Is(err, termdef.ErrTermDoesNotExist):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	case err != nil:
		return err
	}
	return c.JSON(http.StatusCreated, webapi.PoolCreateTermDefinitionResponse{
		TermId: identity.ConvertToString(termID),
		DescRef: webapi.AnyDescRootRef{
			DescId: identity.ConvertToString(ref.DescID),
			DescRn: seqnum.ConvertToInt(ref.DescRN),
		},
	})
}
