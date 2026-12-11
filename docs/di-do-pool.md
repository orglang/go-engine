# Pool domain DI composition

The `internal/pool` package is the composition boundary for pool-domain
hexagons. Its `Package` registers the repositories, application services,
execution API, and asynchronous execution broker through `samber/do/v2`.

## Persistence and service composition

The package provides the repository ports used by pool execution and
description/type/term operations. Concrete persistence details remain inside
their adapter packages; repositories receive `tx.Conn` from callers, so
providers do not acquire a communication or change transaction ownership.

The execution broker and API form a runtime relationship, so subscription is
not hidden inside a lazy provider. The application composition root calls
`execevaladapter.SubscribeBroker(injector)` after registering
`pool.Package`.

## HTTP boundary

Pool operations are part of the shared Ogen API contract. The bootstrap layer
composes the Pool Ogen handler interfaces with the Program and Process
interfaces into one `ogenapi.Handler`, then registers one Ogen server on the
standard-library `http.ServeMux` under `/api/v1/`. Pool adapters do not
register framework-specific routes.

The HTTP listener and graceful-shutdown lifecycle are owned by
`internal/lib/ws` using `net/http`. There is no Echo or legacy Fx route
registration in the production HTTP path.

Runtime expression DTOs and their bidirectional mapping live in
`execeval/adapter`; the former `termexpr` application package has been
removed. Translation/model-only packages do not receive DI modules.
