# Project guidance

## General guidelines

- Do not preserve backward compatibility.
- Choose the simplest implementation that fully meets the current requirements.
- Prefer established, well-maintained libraries over custom implementations.
- Fix the cause, not the symptom.
- Suggest best practices, even if they may require refactoring.
- Prefer verifying information against sources over relying on training-derived knowledge.
- Keep changes focused on the requested task.
- Make behavior-changing assumptions explicit.
- Report what you verified and what you could not verify.

## Structure design

- Separate `Ref`, `Spec`, and `Rec` structures; use `Snap` optionally.
- Reuse common fields through embedding, especially fields from `Ref`.
- Initialize promoted fields directly in struct literals.

## Type conversion

- Prefer conversion functions in `converter_goverter.go`.
- Place hand-written conversion functions in `converter.go`.

## Architecture

This project follows a **screaming hexagonal architecture**: package structure exposes business capabilities, while infrastructure stays at the edges.

- Dependencies point inward. Domain and application code must not depend on drivers, frameworks, or concrete adapters.
- A capability owns the ports it needs. Adapters implement those ports; inject implementations through constructors.
- Keep shared technical contracts in `internal/lib/`. Keep concrete infrastructure integrations in adapter packages.
- `internal/adt/<capability>/` contains generic domain building blocks (ADTs). Keep each capability independent of the Proc and Pool aggregates.
- `internal/proc/` and `internal/pool/` are separate bounded contexts. Their core packages must not depend on each other; compose them at the application boundary.
- Keep application entry points and inbound adapters in `internal/app/`; keep dependency construction and runtime wiring at the outer bootstrap/composition boundary. The executable entry point is `cmd/engine/`.
- `internal/proto/` contains prototypes of the RAST processing pipeline (AST, elaboration, evaluation/execution, and type checking). Treat these as experimental/prototype implementations, not generated artifacts.
- This is an application, not a published Go library. Do not add a speculative `pkg/` directory.

Core packages own their ports; adapters may depend on the core packages whose ports they implement, but core packages must never import adapters. Preserve the dependency rules enforced by `.golangci.yml` (`depguard`), including the Proc, Pool, and ADT boundaries.

## Transactions and persistence

- Core code uses the transaction contracts in `internal/lib/tx`; do not acquire database connections or start transactions in repositories.
- Repositories receive `tx.Conn` and context from the transaction callback. The transactor owns connection and transaction lifetime.
- Use `ExplicitTx` for atomic writes and `ImplicitTx` when only a pooled connection is needed. Nested transactions are unsupported.
- Keep concrete database integration in infrastructure adapters. Follow the accepted transaction contract in [ADR-0001](docs/adr/0001-extensible-transaction-connection.md); do not assume `tx.Conn` is a driver-neutral domain abstraction.

## Go code conventions

Follow [docs/coding-standards.md](docs/coding-standards.md) for naming, file boundaries, core/adapter organization, visibility, and validation boundaries. In particular:

- Organize files by cohesive responsibility; do not create subpackages merely to split files.
- In core packages, rely on the package path for the capability name. In shared adapter packages, use responsibility-first filenames and append a technology suffix only when it distinguishes implementations.
- Keep exported APIs minimal. Do not export symbols solely for tests or hypothetical reuse.
- Treat generated code as an output of its generator. Update the source/configuration and regenerate instead of editing generated files by hand.

## SQL formatting

- Write SQL in Go raw string literals with the first SQL token at column 0, independent of the surrounding Go indentation.
- Put the opening and closing backticks on their own lines for multiline SQL strings.
- Format SQL keywords in uppercase and indent nested clauses and expressions with four spaces.
- Keep SQL structure readable; do not indent SQL to match the Go source indentation.
- Do not add runtime trimming or rewriting of query strings to compensate for source formatting.

## Tests

Follow [docs/testing-standards.md](docs/testing-standards.md).

- Put unit tests beside the package behavior they verify. Keep them deterministic and independent of network services and real databases.
- Put cross-component and PostgreSQL integration tests in `test/it/`, using its shared harness.
- Put externally observable HTTP workflow tests in `test/e2e/`.
- Put each test function in its own `*_test.go` file, named after the behavior or scenario.

## Development workflow

Tool versions are pinned in `mise.toml`; project tasks are defined in `.mise/tasks/`. Prefer these tasks over ad-hoc commands:

- `mise install` — install pinned tools.
- `mise run specs:prepare` / `mise run specs:gate` — prepare or verify TypeSpec and OpenAPI artifacts.
- `mise run sources:prepare` / `mise run sources:gate` — generate sources, format, lint, and run static/architecture analysis.
- `mise run binaries:unit-test` — run unit tests.
- `mise run binaries:integration-test` — run integration tests (requires the test infrastructure described by the harness).
- `mise run binaries:build` — build the Engine executable.
- `mise run binaries:gate` — run the full project gate.
- `mise run hooks:install` — configure the versioned Git hooks.

After changing generator inputs, regenerate and verify the generated artifacts. After code changes, run the narrowest relevant tests first, then the applicable gate. Do not update `go.mod` or `go.sum` manually; use `mise run binaries:lock` when dependency manifests need refreshing.

For architectural decisions and established boundaries, consult the relevant records in [docs/adr/](docs/adr/).
