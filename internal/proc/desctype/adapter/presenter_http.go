package adapter

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"reflect"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/te"
	desctype "orglang/go-engine/internal/proc/desctype/core"
)

type Presenter interface {
	PostOne(http.ResponseWriter, *http.Request)
	GetMany(http.ResponseWriter, *http.Request)
	GetOne(http.ResponseWriter, *http.Request)
}

type httpPresenter struct {
	api desctype.API
	ssr te.Renderer
	log *slog.Logger
}

func newHTTPPresenter(a desctype.API, r te.Renderer, l *slog.Logger) *httpPresenter {
	name := slog.String("name", reflect.TypeFor[httpPresenter]().Name())
	return &httpPresenter{api: a, ssr: r, log: l.With(name)}
}

func RegisterPresenterRoutes(mux *http.ServeMux, p Presenter) {
	mux.HandleFunc("POST /ssr/types", p.PostOne)
	mux.HandleFunc("GET /ssr/types", p.GetMany)
	mux.HandleFunc("GET /ssr/types/{id}", p.GetOne)
}

func (p *httpPresenter) PostOne(w http.ResponseWriter, r *http.Request) {
	var dto ogenapi.ProcTypeDefSpec
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	p.log.Log(ctx, lf.LevelTrace, "posting started", slog.Any("dto", dto))
	if err := dto.Validate(); err != nil {
		p.log.Error("validation failed", slog.Any("dto", dto), slog.Any("error", err))
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	name, err := symbol.ConvertFromString(string(dto.TypeName))
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	descriptionNS, err := uniqsym.ConvertFromString(string(dto.TypeName))
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	descriptionRef, err := p.api.CreateDescription(ctx, descriptionNS)
	if err != nil {
		p.writeInternalError(w, "create description", err)
		return
	}
	expr, err := procTypeExprFromOgen(&dto.TypeExpr)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	decRef, err := p.api.CreateDec(ctx, descriptionRef, typesig.SigSpec{TypeName: name})
	if err != nil {
		p.writeInternalError(w, "create declaration", err)
		return
	}
	defRef, err := p.api.CreateDef(ctx, decRef.RootPtr, desctype.DefSpec{TypeName: name, TypeExpr: expr})
	if err != nil {
		p.writeInternalError(w, "create definition", err)
		return
	}
	snap, err := p.api.RetrieveDefSnapByID(ctx, defRef.TypeID)
	if err != nil {
		p.writeInternalError(w, "retrieve definition", err)
		return
	}
	html, err := p.ssr.Render("view-one", ViewFromDefSnap(snap))
	if err != nil {
		p.writeInternalError(w, "render definition", err)
		return
	}
	p.log.Log(ctx, lf.LevelTrace, "posting succeed", slog.Any("typeID", snap.TypeID))
	p.writeHTML(w, html)
}

func (p *httpPresenter) GetMany(w http.ResponseWriter, r *http.Request) {
	ids, err := p.api.RetrieveTypeIDs(r.Context())
	if err != nil {
		p.writeInternalError(w, "retrieve type IDs", err)
		return
	}
	html, err := p.ssr.Render("view-many", ids)
	if err != nil {
		p.writeInternalError(w, "render definitions", err)
		return
	}
	p.writeHTML(w, html)
}

func (p *httpPresenter) GetOne(w http.ResponseWriter, r *http.Request) {
	rawID := r.PathValue("id")
	id, err := identity.ConvertFromString(rawID)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	p.log.Log(ctx, lf.LevelTrace, "getting started", slog.Any("typeID", id))
	snap, err := p.api.RetrieveDefSnapByID(ctx, id)
	if err != nil {
		p.writeInternalError(w, "retrieve definition", err)
		return
	}
	html, err := p.ssr.Render("view-one", ViewFromDefSnap(snap))
	if err != nil {
		p.writeInternalError(w, "render definition", err)
		return
	}
	p.log.Log(ctx, lf.LevelTrace, "getting succeed", slog.Any("typeID", snap.TypeID))
	p.writeHTML(w, html)
}

func (p *httpPresenter) writeHTML(w http.ResponseWriter, html []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(html)
}

func (p *httpPresenter) writeInternalError(w http.ResponseWriter, operation string, err error) {
	p.log.Error(operation, slog.Any("error", err))
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}
