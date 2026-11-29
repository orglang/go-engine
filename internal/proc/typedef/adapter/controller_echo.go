package adapter

import (
	"errors"
	"log/slog"
	"net/http"
	"reflect"

	"github.com/labstack/echo/v5"

	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/progroot"
	"orglang/go-engine/internal/adt/seqnum"
	"orglang/go-engine/internal/adt/uniqsym"
	webapi "orglang/go-engine/internal/app/web/api"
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

type createProgramRequest struct {
	TypeQN string `json:"type_qn"`
}

type programRefResponse struct {
	ProgID string `json:"prog_id"`
	ProgRN int64  `json:"prog_rn"`
}

type createProgramResponse struct {
	ProgRef programRefResponse `json:"prog_ref"`
}

type createTypeDefinitionRequest struct {
	Spec webapi.ProcTypeDefSpec `json:"spec"`
}

type createTypeDefinitionResponse struct {
	TypeID  string             `json:"type_id"`
	ProgRef programRefResponse `json:"prog_ref"`
}

func (h *controllerEcho) CreateProcProgram(c *echo.Context) error {
	var dto createProgramRequest
	if err := c.Bind(&dto); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := webapi.ValidateQualifiedName(dto.TypeQN); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	qn, err := uniqsym.ConvertFromString(dto.TypeQN)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	ref, err := h.api.CreateProgram(c.Request().Context(), qn)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, createProgramResponse{ProgRef: programRefResponse{
		ProgID: identity.ConvertToString(ref.ProgID),
		ProgRN: seqnum.ConvertToInt(ref.ProgRN),
	}})
}

func (h *controllerEcho) CreateProcessTypeDefinition(c *echo.Context) error {
	progID, err := identity.ConvertFromString(c.Param("progId"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	var dto createTypeDefinitionRequest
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
	snap, err := h.api.Create(c.Request().Context(), progID, spec)
	if errors.Is(err, progroot.ErrDoesNotExist) {
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	}
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, createTypeDefinitionResponse{
		TypeID: identity.ConvertToString(snap.TypeID),
		ProgRef: programRefResponse{
			ProgID: identity.ConvertToString(snap.ProgRef.ProgID),
			ProgRN: seqnum.ConvertToInt(snap.ProgRef.ProgRN),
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
