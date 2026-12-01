package adapter

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"strconv"

	"github.com/labstack/echo/v5"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	symbol "orglang/go-engine/internal/adt/symbol/core"
	uniqsym "orglang/go-engine/internal/adt/uniqsym/core"
	webapi "orglang/go-engine/internal/app/web/api"
	typedef "orglang/go-engine/internal/pool/typedef/core"
)

type GeneratedController interface {
	CreatePoolDescription(*echo.Context) error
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

func (h *controllerEcho) CreatePoolDescription(c *echo.Context) error {
	var dto webapi.PoolCreateDescriptionRequest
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
	return c.JSON(http.StatusCreated, webapi.PoolCreateDescriptionResponse{DescRef: webapi.AnyDescRootRef{
		DescId: identity.ConvertToString(ref.DescID),
		DescRn: seqnum.ConvertToInt(ref.DescRN),
	}})
}

func (h *controllerEcho) CreatePoolTypeDefinition(c *echo.Context) error {
	descID, err := identity.ConvertFromString(c.Param("descId"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	revision, err := strconv.ParseInt(c.QueryParam("rn"), 10, 64)
	if err != nil || revision < 1 {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid description revision")
	}
	var dto webapi.PoolCreateTypeDefinitionRequest
	if err := c.Bind(&dto); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := dto.Spec.Validate(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	spec, err := poolTypeDefSpecToCore(dto.Spec)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	expectedRoot := descroot.RootRef{DescID: descID, DescRN: seqnum.ADT(revision)}
	typeID, descRef, err := h.api.CreateTypeDefinition(c.Request().Context(), expectedRoot, spec)
	switch {
	case errors.Is(err, descroot.ErrConcurrentModification):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, descroot.ErrDoesNotExist):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	case err != nil:
		return err
	}
	return c.JSON(http.StatusCreated, webapi.PoolCreateTypeDefinitionResponse{
		TypeId: identity.ConvertToString(typeID),
		DescRef: webapi.AnyDescRootRef{
			DescId: identity.ConvertToString(descRef.DescID),
			DescRn: seqnum.ConvertToInt(descRef.DescRN),
		},
	})
}

func poolTypeDefSpecToCore(dto webapi.PoolTypeDefSpec) (typedef.DefSpec, error) {
	name, err := symbol.ConvertFromString(dto.TypeName)
	if err != nil {
		return typedef.DefSpec{}, err
	}
	expr, err := poolTypeExprToCore(dto.Expr)
	if err != nil {
		return typedef.DefSpec{}, err
	}
	return typedef.DefSpec{TypeName: name, TypeExpr: expr}, nil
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
