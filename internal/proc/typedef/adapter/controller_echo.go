package adapter

import (
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"strconv"

	"github.com/labstack/echo/v5"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/descroot"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/uniqsym"
	webapi "orglang/go-engine/internal/app/web/api"
	typedef "orglang/go-engine/internal/proc/typedef/core"
)

type GeneratedController interface {
	CreateProcDescription(*echo.Context) error
	CreateProcessTypeDefinition(*echo.Context) error
	GetProcessTypeDefinition(*echo.Context, string, webapi.GetProcessTypeDefinitionParams) error
}

type controllerEcho struct {
	api typedef.API
	log *slog.Logger
}

var _ GeneratedController = (*controllerEcho)(nil)

func newControllerEcho(a typedef.API, l *slog.Logger) *controllerEcho {
	name := slog.String("name", reflect.TypeFor[controllerEcho]().Name())
	return &controllerEcho{api: a, log: l.With(name)}
}

func (h *controllerEcho) CreateProcDescription(c *echo.Context) error {
	var dto webapi.ProcCreateDescriptionRequest
	if err := c.Bind(&dto); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := dto.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	descNS, err := uniqsym.ConvertFromString(dto.DescNs)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	ref, err := h.api.CreateDescription(c.Request().Context(), descNS)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, webapi.ProcCreateDescriptionResponse{DescRef: webapi.AnyDescRootRef{
		DescId: identity.ConvertToString(ref.DescID),
		DescRn: seqnum.ConvertToInt(ref.DescRN),
	}})
}

func (h *controllerEcho) CreateProcessTypeDefinition(c *echo.Context) error {
	descID, err := identity.ConvertFromString(c.Param("descriptionId"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	revision, err := strconv.ParseInt(c.QueryParam("rn"), 10, 64)
	if err != nil || revision < 1 {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid description revision")
	}
	var dto webapi.ProcCreateTypeDefinitionRequest
	// TODO: Reject duplicate JSON object names, including inside expression unions.
	if err := c.Bind(&dto); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := dto.Spec.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	spec, err := DefSpecFromGenerated(dto.Spec)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	expectedRoot := descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(revision)}
	snap, err := h.api.CreateTypeDefinition(c.Request().Context(), expectedRoot, spec)
	switch {
	case errors.Is(err, descroot.ErrConcurrentModification):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, descroot.ErrDoesNotExist):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	case err != nil:
		return err
	}
	return c.JSON(http.StatusCreated, webapi.ProcCreateTypeDefinitionResponse{
		TypeId: identity.ConvertToString(snap.TypeID),
		DescRef: webapi.AnyDescRootRef{
			DescId: identity.ConvertToString(snap.DescRef.DescID),
			DescRn: seqnum.ConvertToInt(snap.DescRef.DescRN),
		},
	})
}

func (h *controllerEcho) GetProcessTypeDefinition(c *echo.Context, id string, _ webapi.GetProcessTypeDefinitionParams) error {
	typeID, err := identity.ConvertFromString(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	snap, err := h.api.RetrieveSnap(c.Request().Context(), typeID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, DefSnapToGenerated(snap))
}
