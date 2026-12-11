# Shared infrastructure DI packages

The production application uses `samber/do/v2` at the composition boundary.
Domain and application constructors continue to receive their dependencies
explicitly; the injector stays in package wiring and the bootstrap layer.

## Production infrastructure

- `internal/lib/lf.Package` lazily provides the shared `*slog.Logger`.
- `internal/lib/kv.Package` lazily provides the `kv.Loader` port. It resolves
  the logger from the same injector and returns reference-configuration read
  errors to the caller instead of panicking.
- `internal/lib/db.Package` provides PostgreSQL storage configuration and the
  `tx.Transactor`. Pool readiness is registered with `app.Lifecycle`, while
  pool closure is owned by a `samber/do` shutdown resource.
- `internal/lib/wp.Package` provides the worker-pool implementations and
  registers shutdown resources. Application shutdown cancels the shared task
  context, stops accepting work, and waits for accepted tasks to finish,
  subject to the caller's shutdown context.
- `internal/lib/ws.Package` provides the standard-library `http.Server` and
  `http.ServeMux`. Its lifecycle hook binds the TCP listener synchronously
  during startup and gracefully shuts down the server.

The bootstrap composition in `internal/bootstrap` resolves the infrastructure
and domain packages, registers the single Ogen API server under `/api/v1/`,
and mounts the SSR/web presenters as standard-library HTTP handlers.

A minimal composition is:

```go
injector := do.New(
    lf.Package,
    kv.Package,
)
loader, err := do.Invoke[kv.Loader](injector)
```

The configuration loader is lazy: the reference file is read when
`kv.Loader` is first invoked. The required `reference.yaml` remains an eager
startup requirement at the point of resolution; the optional
`application.yaml` continues to fall back to defaults when absent.
