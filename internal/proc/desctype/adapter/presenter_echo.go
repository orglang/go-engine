package adapter

import (
	"log/slog"
	"net/http"
	"reflect"

	"github.com/labstack/echo/v5"

	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/te"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	"orglang/go-engine/internal/adt/uniqsym"
	webapi "orglang/go-engine/internal/app/web/api"
	desctype "orglang/go-engine/internal/proc/desctype/core"
)

type Presenter interface {
	PostOne(*echo.Context) error
	GetMany(*echo.Context) error
	GetOne(*echo.Context) error
}

type echoPresenter struct {
	api desctype.API
	ssr te.Renderer
	log *slog.Logger
}

func newEchoPresenter(a desctype.API, r te.Renderer, l *slog.Logger) *echoPresenter {
	name := slog.String("name", reflect.TypeFor[echoPresenter]().Name())
	return &echoPresenter{a, r, l.With(name)}
}

func RegisterPresenterRoutes(e *echo.Echo, p Presenter) error {
	e.POST("/ssr/types", p.PostOne)
	e.GET("/ssr/types", p.GetMany)
	e.GET("/ssr/types/:id", p.GetOne)
	return nil
}
func cfgEchoPresenter(e *echo.Echo, p *echoPresenter) error { return RegisterPresenterRoutes(e, p) }

func (p *echoPresenter) PostOne(c *echo.Context) error {
	var dto webapi.ProcTypeDefSpec
	if err := c.Bind(&dto); err != nil {
		p.log.Error("binding failed", slog.Any("dto", reflect.TypeOf(dto)))
		return err
	}
	ctx := c.Request().Context()
	p.log.Log(ctx, lf.LevelTrace, "posting started", slog.Any("dto", dto))
	if err := dto.Validate(); err != nil {
		p.log.Error("validation failed", slog.Any("dto", dto))
		return err
	}
	name, err := symbol.ConvertFromString(dto.TypeName)
	if err != nil {
		p.log.Error("conversion failed", slog.Any("dto", dto))
		return err
	}
	descriptionNS, err := uniqsym.ConvertFromString(dto.TypeName)
	if err != nil {
		return err
	}
	descriptionRef, err := p.api.CreateDescription(ctx, descriptionNS)
	if err != nil {
		return err
	}
	expr, err := exprSpecFromGenerated(dto.TypeExpr)
	if err != nil {
		return err
	}
	decRef, err := p.api.CreateDec(ctx, descriptionRef, typesig.SigSpec{TypeName: name})
	if err != nil {
		return err
	}
	defRef, err := p.api.CreateDef(ctx, decRef.RootRef, desctype.DefSpec{TypeName: name, TypeExpr: expr})
	if err != nil {
		return err
	}
	snap, err := p.api.RetrieveDefSnapByID(ctx, defRef.TypeID)
	if err != nil {
		return err
	}
	html, err := p.ssr.Render("view-one", ViewFromDefSnap(snap))
	if err != nil {
		p.log.Error("rendering failed", slog.Any("snap", snap))
		return err
	}
	p.log.Log(ctx, lf.LevelTrace, "posting succeed", slog.Any("typeID", snap.TypeID))
	return c.HTMLBlob(http.StatusOK, html)
}

func (p *echoPresenter) GetMany(c *echo.Context) error {
	ids, err := p.api.RetrieveTypeIDs(c.Request().Context())
	if err != nil {
		return err
	}
	html, err := p.ssr.Render("view-many", ids)
	if err != nil {
		p.log.Error("rendering failed", slog.Any("ids", ids))
		return err
	}
	return c.HTMLBlob(http.StatusOK, html)
}

func (p *echoPresenter) GetOne(c *echo.Context) error {
	id, err := identity.ConvertFromString(c.Param("id"))
	if err != nil {
		p.log.Error("conversion failed", slog.String("id", c.Param("id")))
		return err
	}
	ctx := c.Request().Context()
	p.log.Log(ctx, lf.LevelTrace, "getting started", slog.Any("typeID", id))
	snap, err := p.api.RetrieveDefSnapByID(ctx, id)
	if err != nil {
		return err
	}
	html, err := p.ssr.Render("view-one", ViewFromDefSnap(snap))
	if err != nil {
		p.log.Error("rendering failed", slog.Any("snap", snap))
		return err
	}
	p.log.Log(ctx, lf.LevelTrace, "getting succeed", slog.Any("typeID", snap.TypeID))
	return c.HTMLBlob(http.StatusOK, html)
}
