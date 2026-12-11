package adapter

import (
	"embed"
	"html/template"
	"log/slog"
	"net/http"
	"reflect"

	"github.com/Masterminds/sprig/v3"

	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/te"
	"orglang/go-engine/internal/proc/descterm/core"
)

type Presenter interface {
	GetSnap(http.ResponseWriter, *http.Request)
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

func RegisterPresenterRoutes(mux *http.ServeMux, p Presenter) {
	mux.HandleFunc("GET /ssr/decs/{id}", p.GetSnap)
}

func (p *presenter) GetSnap(w http.ResponseWriter, r *http.Request) {
	id, err := identity.ConvertFromString(r.PathValue("id"))
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	p.log.Log(ctx, lf.LevelTrace, "getting started", slog.Any("termID", id))
	dec, err := p.api.RetrieveDecByID(ctx, id)
	if err != nil {
		p.log.Error("retrieve declaration", slog.Any("error", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	view := DecSnapView{TermRef: TermRefView{TermID: dec.TermID, DescID: dec.DescID, DescRN: dec.DescRN}}
	html, err := p.renderer.Render("view-one", view)
	if err != nil {
		p.log.Error("rendering failed", slog.Any("declaration", dec), slog.Any("error", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	p.log.Log(ctx, lf.LevelTrace, "getting succeed", slog.Any("termID", dec.TermID))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(html)
}

//go:embed all:vp
var vpFs embed.FS
