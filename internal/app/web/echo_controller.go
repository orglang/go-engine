package web

import (
	"log/slog"
	"net/http"
	"reflect"

	"orglang/go-engine/internal/lib/te"
	desctype "orglang/go-engine/internal/proc/desctype/core"
)

// Controller is the inbound HTTP port for the web application.
type Controller interface {
	Home(http.ResponseWriter, *http.Request)
}

// RegisterRoutes registers the web application's HTTP routes.
func RegisterRoutes(mux *http.ServeMux, h Controller) {
	mux.HandleFunc("GET /{$}", h.Home)
}

type controllerHTTP struct {
	api desctype.API
	ssr te.Renderer
	log *slog.Logger
}

func newControllerHTTP(a desctype.API, r te.Renderer, l *slog.Logger) *controllerHTTP {
	name := slog.String("name", reflect.TypeFor[controllerHTTP]().Name())
	return &controllerHTTP{api: a, ssr: r, log: l.With(name)}
}

func (h *controllerHTTP) Home(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	refs, err := h.api.RetrieveTypeIDs(ctx)
	if err != nil {
		h.log.Error("retrieve type IDs", slog.Any("error", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	html, err := h.ssr.Render("home.html", refs)
	if err != nil {
		h.log.Error("render home page", slog.Any("error", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(html)
}
