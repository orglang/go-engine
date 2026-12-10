package bootstrap

import (
	"context"
	"errors"
	"net/http"

	"github.com/samber/do/v2"

	"orglang/go-engine/internal/app"
	"orglang/go-engine/internal/app/web"
	apihandler "orglang/go-engine/internal/app/web/api/handler"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	"orglang/go-engine/internal/lib/db"
	"orglang/go-engine/internal/lib/diagnostic"
	"orglang/go-engine/internal/lib/kv"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/tx"
	"orglang/go-engine/internal/lib/ws"
	"orglang/go-engine/internal/pool"
	poolexecevaladapter "orglang/go-engine/internal/pool/execeval/adapter"
	"orglang/go-engine/internal/proc"
	procdesctermadapter "orglang/go-engine/internal/proc/descterm/adapter"
	procdesctypeadapter "orglang/go-engine/internal/proc/desctype/adapter"
	programadapter "orglang/go-engine/internal/prog/adapter"
)

// New builds the production application with samber/do. It prepares routes
// and subscriptions but leaves resource startup to the caller.
func New() (*app.App, error) {
	return NewWithPackages(
		lf.Package,
		kv.Package,
		db.Package,
		ws.Package,
		pool.Package,
		proc.Package,
		programadapter.Package,
		web.Package,
	)
}

// NewWithPackages composes an application from the supplied packages.
// It is also the composition seam used by tests and alternative entrypoints.
func NewWithPackages(packages ...func(do.Injector)) (*app.App, error) {
	application := app.NewApp(packages...)
	injector := application.Container()

	// Resolve the transactor first so database readiness is registered before
	// the HTTP listener's lifecycle hook.
	if _, err := do.Invoke[tx.Transactor](injector); err != nil {
		return stopAfterError(application, err)
	}

	server, err := do.Invoke[*http.ServeMux](injector)
	if err != nil {
		return stopAfterError(application, err)
	}

	handler, err := apihandler.NewFromInjector(injector)
	if err != nil {
		return stopAfterError(application, err)
	}
	routeMiddleware := func(next http.Handler) http.Handler { return next }
	if diagnosticMode(injector) {
		routeMiddleware = diagnostic.Middleware
	}
	if err := registerAPIRoutes(server, handler, routeMiddleware); err != nil {
		return stopAfterError(application, err)
	}

	webController, err := do.Invoke[web.Controller](injector)
	if err != nil {
		return stopAfterError(application, err)
	}
	web.RegisterRoutes(server, webController)

	termPresenter, err := do.Invoke[procdesctermadapter.Presenter](injector)
	if err != nil {
		return stopAfterError(application, err)
	}
	procdesctermadapter.RegisterPresenterRoutes(server, termPresenter)

	typePresenter, err := do.Invoke[procdesctypeadapter.Presenter](injector)
	if err != nil {
		return stopAfterError(application, err)
	}
	procdesctypeadapter.RegisterPresenterRoutes(server, typePresenter)

	if err := poolexecevaladapter.SubscribeBroker(injector); err != nil {
		return stopAfterError(application, err)
	}

	return application, nil
}

func registerAPIRoutes(server *http.ServeMux, handler ogenapi.Handler, middleware func(http.Handler) http.Handler) error {
	ogenServer, err := ogenapi.NewServer(handler, ogenapi.WithErrorHandler(ogenErrorHandler))
	if err != nil {
		return err
	}
	server.Handle("/api/v1/", middleware(ogenServer))
	return nil
}

func stopAfterError(application *app.App, cause error) (*app.App, error) {
	return nil, errors.Join(cause, application.Stop(context.Background()))
}

type diagnosticConfig struct {
	Protocol diagnosticProtocolConfig `mapstructure:"protocol"`
}

type diagnosticProtocolConfig struct {
	HTTP diagnosticHTTPConfig `mapstructure:"http"`
}

type diagnosticHTTPConfig struct {
	DiagnosticMode bool `mapstructure:"diagnostic_mode"`
}

func diagnosticMode(injector do.Injector) bool {
	loader, err := do.Invoke[kv.Loader](injector)
	if err != nil {
		return false
	}
	var config diagnosticConfig
	if err := loader.Load("exchange", &config); err != nil {
		return false
	}
	return config.Protocol.HTTP.DiagnosticMode
}
