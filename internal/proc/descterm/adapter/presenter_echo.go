package adapter

import (
	"embed"
	"html/template"
	"log/slog"
	"net/http"
	"reflect"

	"github.com/Masterminds/sprig/v3"
	"github.com/labstack/echo/v5"

	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/te"
	"orglang/go-engine/internal/proc/descterm/core"
)

type Presenter interface {
	GetRefs(*echo.Context) error
	GetSnap(*echo.Context) error
}
type presenter struct {
	api      core.API
	renderer te.Renderer
	log      *slog.Logger
}
type TermRefView struct {
	TermID identity.ADT `json:"TermID"`
	DescID identity.ADT `json:"DescID"`
	DescRN seqnum.ADT   `json:"DescRN"`
}
type DecSnapView struct {
	TermRef TermRefView `json:"ref"`
}

func newPresenter(api core.API, log *slog.Logger) (*presenter, error) {
	name := slog.String("name", reflect.TypeFor[presenter]().Name())
	t, err := template.New("proc/descterm").Funcs(sprig.FuncMap()).ParseFS(vpFs, "vp/bs5/*.html")
	if err != nil {
		return nil, err
	}
	return &presenter{api: api, renderer: te.NewRendererStdlib(t, log), log: log.With(name)}, nil
}
func RegisterPresenterRoutes(e *echo.Echo, p Presenter) error {
	e.GET("/ssr/decs", p.GetRefs)
	e.GET("/ssr/decs/:id", p.GetSnap)
	return nil
}
func (p *presenter) GetRefs(c *echo.Context) error {
	ids, err := p.api.GetDecIDs(c.Request().Context())
	if err != nil {
		return err
	}
	html, err := p.renderer.Render("view-many", ids)
	if err != nil {
		p.log.Error("rendering failed", slog.Any("ids", ids))
		return err
	}
	return c.HTMLBlob(http.StatusOK, html)
}
func (p *presenter) GetSnap(c *echo.Context) error {
	id, err := identity.ConvertFromString(c.Param("id"))
	if err != nil {
		return err
	}
	ctx := c.Request().Context()
	p.log.Log(ctx, lf.LevelTrace, "getting started", slog.Any("termID", id))
	dec, err := p.api.GetDecByID(ctx, id)
	if err != nil {
		return err
	}
	view := DecSnapView{TermRef: TermRefView{TermID: dec.TermID, DescID: dec.DescRef.DescID, DescRN: dec.DescRef.DescRN}}
	html, err := p.renderer.Render("view-one", view)
	if err != nil {
		p.log.Error("rendering failed", slog.Any("declaration", dec))
		return err
	}
	p.log.Log(ctx, lf.LevelTrace, "getting succeed", slog.Any("termID", dec.TermID))
	return c.HTMLBlob(http.StatusOK, html)
}

//go:embed all:vp
var vpFs embed.FS
