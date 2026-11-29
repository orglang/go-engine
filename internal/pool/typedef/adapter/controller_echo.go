package adapter

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"

	"github.com/labstack/echo/v5"

	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/progroot"
	"orglang/go-engine/internal/adt/seqnum"
	"orglang/go-engine/internal/adt/uniqsym"
	webapi "orglang/go-engine/internal/app/web/api"
	typedef "orglang/go-engine/internal/pool/typedef/core"
)

type GeneratedController interface {
	CreatePoolProgram(*echo.Context) error
	CreatePoolTypeDefinition(*echo.Context) error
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
	Spec webapi.PoolTypeDefSpec `json:"spec"`
}

type createTypeDefinitionResponse struct {
	TypeID  string             `json:"type_id"`
	ProgRef programRefResponse `json:"prog_ref"`
}

func (h *controllerEcho) CreatePoolProgram(c *echo.Context) error {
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

func (h *controllerEcho) CreatePoolTypeDefinition(c *echo.Context) error {
	progID, err := identity.ConvertFromString(c.Param("progId"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	var dto createTypeDefinitionRequest
	if err := c.Bind(&dto); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := dto.Spec.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	qn, err := uniqsym.ConvertFromString(dto.Spec.Qn)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	expr, err := poolTypeExprToCore(dto.Spec.Expr)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	typeID, progRef, err := h.api.Create(c.Request().Context(), progID, typedef.DefSpec{TypeQN: qn, TypeExpr: expr})
	if errors.Is(err, progroot.ErrDoesNotExist) {
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	}
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, createTypeDefinitionResponse{
		TypeID: identity.ConvertToString(typeID),
		ProgRef: programRefResponse{
			ProgID: identity.ConvertToString(progRef.ProgID),
			ProgRN: seqnum.ConvertToInt(progRef.ProgRN),
		},
	})
}

func poolTypeExprToCore(dto webapi.PoolTypeExprSpec) (typedef.ExprSpec, error) {
	kind, err := dto.Discriminator()
	if err != nil {
		return nil, fmt.Errorf("read pool type expression kind: %w", err)
	}
	switch kind {
	case "one":
		return typedef.OneSpec{}, nil
	case "link":
		spec, err := dto.AsPoolTypeLinkSpec()
		if err != nil {
			return nil, err
		}
		qn, err := uniqsym.ConvertFromString(spec.Link.TypeQn)
		if err != nil {
			return nil, err
		}
		return typedef.LinkSpec{TypeQN: qn}, nil
	case "plus":
		spec, err := dto.AsPoolTypePlusSpec()
		if err != nil {
			return nil, err
		}
		qns, err := poolTypeQNsToCore(spec.ProcQns)
		if err != nil {
			return nil, err
		}
		cont, err := poolTypeExprToCore(spec.ContExpr)
		if err != nil {
			return nil, err
		}
		return typedef.PlusSpec{ProcQNs: qns, ContExpr: cont}, nil
	case "with":
		spec, err := dto.AsPoolTypeWithSpec()
		if err != nil {
			return nil, err
		}
		qns, err := poolTypeQNsToCore(spec.ProcQns)
		if err != nil {
			return nil, err
		}
		cont, err := poolTypeExprToCore(spec.ContExpr)
		if err != nil {
			return nil, err
		}
		return typedef.WithSpec{ProcQNs: qns, ContExpr: cont}, nil
	case "up":
		spec, err := dto.AsPoolTypeUpSpec()
		if err != nil {
			return nil, err
		}
		cont, err := poolTypeExprToCore(spec.ContExpr)
		if err != nil {
			return nil, err
		}
		return typedef.UpSpec{ContExpr: cont}, nil
	case "down":
		spec, err := dto.AsPoolTypeDownSpec()
		if err != nil {
			return nil, err
		}
		cont, err := poolTypeExprToCore(spec.ContExpr)
		if err != nil {
			return nil, err
		}
		return typedef.DownSpec{ContExpr: cont}, nil
	default:
		return nil, fmt.Errorf("unsupported pool type expression kind %q", kind)
	}
}

func poolTypeQNsToCore(values []string) ([]uniqsym.ADT, error) {
	result := make([]uniqsym.ADT, len(values))
	for i, value := range values {
		qn, err := uniqsym.ConvertFromString(value)
		if err != nil {
			return nil, err
		}
		result[i] = qn
	}
	return result, nil
}
