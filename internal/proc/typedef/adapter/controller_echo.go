package adapter

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"strconv"

	"github.com/labstack/echo/v5"

	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/progroot"
	"orglang/go-engine/internal/adt/seqnum"
	"orglang/go-engine/internal/adt/uniqsym"
	webapi "orglang/go-engine/internal/app/web/api"
	"orglang/go-engine/internal/lib/jsonx"
	typedef "orglang/go-engine/internal/proc/typedef/core"
)

type GeneratedController interface {
	CreateProcProgram(*echo.Context) error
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

func (h *controllerEcho) CreateProcProgram(c *echo.Context) error {
	var dto webapi.ProcCreateProgramRequest
	if err := c.Bind(&dto); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := dto.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	progNS, err := uniqsym.ConvertFromString(dto.ProgNs)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	ref, err := h.api.CreateProgram(c.Request().Context(), progNS)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, webapi.ProcCreateProgramResponse{ProgRef: webapi.AnyProgRootRef{
		ProgId: identity.ConvertToString(ref.ProgID),
		ProgRn: seqnum.ConvertToInt(ref.ProgRN),
	}})
}

func (h *controllerEcho) CreateProcessTypeDefinition(c *echo.Context) error {
	progID, err := identity.ConvertFromString(c.Param("progId"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	revision, err := strconv.ParseInt(c.QueryParam("rn"), 10, 64)
	if err != nil || revision < 1 {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid program revision")
	}
	var dto webapi.ProcCreateTypeDefinitionRequest
	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := jsonx.RejectDuplicateObjectKeys(body); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	c.Request().Body = io.NopCloser(bytes.NewReader(body))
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
	expectedRoot := progroot.RootRef{ProgID: progID, ProgRN: seqnum.ADT(revision)}
	snap, err := h.api.CreateTypeDefinition(c.Request().Context(), expectedRoot, spec)
	switch {
	case errors.Is(err, progroot.ErrConcurrentModification):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, progroot.ErrDoesNotExist):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	case err != nil:
		return err
	}
	return c.JSON(http.StatusCreated, webapi.ProcCreateTypeDefinitionResponse{
		TypeId: identity.ConvertToString(snap.TypeID),
		ProgRef: webapi.AnyProgRootRef{
			ProgId: identity.ConvertToString(snap.ProgRef.ProgID),
			ProgRn: seqnum.ConvertToInt(snap.ProgRef.ProgRN),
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
