package ws

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"sync"
	"time"

	"github.com/samber/do/v2"

	"orglang/go-engine/internal/app"
	"orglang/go-engine/internal/lib/kv"
)

var Package = do.Package(
	do.Lazy[exchangeCS](func(i do.Injector) (exchangeCS, error) {
		loader, err := do.Invoke[kv.Loader](i)
		if err != nil {
			return exchangeCS{}, err
		}
		return newExchangeCS(loader)
	}),
	do.Lazy[*httpServerResource](func(i do.Injector) (*httpServerResource, error) {
		config, err := do.Invoke[exchangeCS](i)
		if err != nil {
			return nil, err
		}
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		lifecycle, err := do.Invoke[app.Lifecycle](i)
		if err != nil {
			return nil, err
		}

		mux := http.NewServeMux()
		handler := requestLogger(logger, recoverHTTP(mux, logger))
		server := &http.Server{
			Addr:              fmt.Sprintf(":%d", config.Protocol.HTTP.Port),
			Handler:           handler,
			ReadHeaderTimeout: 5 * time.Second,
		}
		resource := &httpServerResource{server: server, shutdownDone: make(chan struct{})}
		if err := lifecycle.Append(app.Hook{OnStart: resource.start, OnStop: resource.Shutdown}); err != nil {
			return nil, err
		}
		return resource, nil
	}),
	do.Lazy[*http.ServeMux](func(i do.Injector) (*http.ServeMux, error) {
		resource, err := do.Invoke[*httpServerResource](i)
		if err != nil {
			return nil, err
		}
		mux, ok := resource.server.Handler.(http.Handler)
		if !ok {
			return nil, errors.New("HTTP server handler is not configured")
		}
		_ = mux
		return resource.mux, nil
	}),
)

func requestLogger(logger *slog.Logger, next http.Handler) http.Handler {
	log := logger.With(slog.String("name", "httpServer"))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		log.Info("request completed",
			slog.String("method", r.Method),
			slog.String("uri", r.URL.RequestURI()),
			slog.Int("status", recorder.status),
			slog.Duration("latency", time.Since(start)),
		)
	})
}

func recoverHTTP(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if value := recover(); value != nil {
				logger.Error("request panic", slog.Any("panic", value), slog.String("stack", string(debug.Stack())))
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (w *statusRecorder) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

type httpServerResource struct {
	server       *http.Server
	mux          *http.ServeMux
	listener     net.Listener
	serveDone    chan error
	shutdownOnce sync.Once
	shutdownDone chan struct{}
	shutdownErr  error
}

func (r *httpServerResource) start(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	listener, err := net.Listen("tcp", r.server.Addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", r.server.Addr, err)
	}
	r.listener = listener
	r.serveDone = make(chan error, 1)
	go func() {
		err := r.server.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		r.serveDone <- err
		close(r.serveDone)
	}()
	return nil
}

func (r *httpServerResource) Shutdown(ctx context.Context) error {
	r.shutdownOnce.Do(func() {
		go func() {
			var errs []error
			if r.listener != nil {
				if err := r.server.Shutdown(ctx); err != nil {
					errs = append(errs, err)
					_ = r.server.Close()
				}
				if r.serveDone != nil {
					if err := <-r.serveDone; err != nil {
						errs = append(errs, err)
					}
				}
			}
			r.shutdownErr = errors.Join(errs...)
			close(r.shutdownDone)
		}()
	})
	select {
	case <-r.shutdownDone:
		return r.shutdownErr
	case <-ctx.Done():
		return ctx.Err()
	}
}
