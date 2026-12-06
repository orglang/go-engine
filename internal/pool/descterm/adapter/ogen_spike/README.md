# Ogen Pool Description adapter spike

This nested Go module keeps the Ogen experiment out of the application's
production dependency graph and leaves the current Echo/oapi-codegen path
untouched.

The generated Ogen server has one API-wide `Handler` interface. The
`spike.Handler` embeds a fallback implementation of that interface and
overrides the three operations currently owned by the Pool Description Term
adapter. Other operations continue through the fallback. A full migration can
compose more adapter slices in the same way and mount one Ogen server.

The test uses `ogen.UnimplementedHandler` as the fallback to verify both
sides of the composition: the Pool Description operation is routed to its
adapter, while an operation owned by another adapter receives the fallback's
501 response.

Run from this directory:

```sh
go test ./...
```

This prototype intentionally does not adapt the existing Echo controller.
Ogen handlers receive typed request values and a `context.Context`, not an
Echo context or response writer. The next implementation step is to extract
the three operations' application logic behind a transport-neutral interface,
then implement that interface from both the current Echo controller and the
Ogen adapter during the migration window.
