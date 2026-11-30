package adapter

import (
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"strconv"

	"github.com/labstack/echo/v5"

	identity "orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	webapi "orglang/go-engine/internal/app/web/api"
	termdef "orglang/go-engine/internal/proc/termdef/core"
)

// DefinitionController handles the generated HTTP endpoint for process Definitions.
type DefinitionController struct {
	api termdef.API
	log *slog.Logger
}

func NewDefinitionController(api termdef.API, l *slog.Logger) *DefinitionController {
	name := slog.String("name", reflect.TypeFor[DefinitionController]().Name())
	return &DefinitionController{api: api, log: l.With(name)}
}

func (h *DefinitionController) GetProcessDefinition(c *echo.Context, id string, _ webapi.GetProcessDefinitionParams) error {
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

func (h *DefinitionController) CreateProcessTermDefinition(c *echo.Context) error {
	descID, err := identity.ConvertFromString(c.Param("descId"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	revision, err := strconv.ParseInt(c.QueryParam("rn"), 10, 64)
	if err != nil || revision < 1 {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid description revision")
	}
	var dto webapi.ProcCreateTermDefinitionRequest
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
	ref, err := h.api.CreateDefinition(c.Request().Context(), descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(revision)}, termID, spec)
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
	return c.JSON(http.StatusCreated, webapi.ProcCreateTermDefinitionResponse{
		TermId: identity.ConvertToString(termID),
		DescRef: webapi.AnyDescRootRef{
			DescId: identity.ConvertToString(ref.DescID),
			DescRn: seqnum.ConvertToInt(ref.DescRN),
		},
	})
}
