# Coding Standards

These standards apply to Go source code in this repository. They complement the architecture decisions documented in [ADRs](adr/).

## Data type design

### Core packages

Each ADT at `internal/adt/<name>` has a dedicated `core` package that owns its public domain model and invariants, with adapters in the sibling `adapter` package.

Name files by responsibility:
- `contract.go` — ports, interfaces, and types directly associated with those contracts.
- `model.go` — the primary domain model.
- `model_<name>.go` — an additional domain model when needed to distinguish multiple models in the package.
- `service.go` — service type and constructor.
- `service_<operation>.go` — one public service operation.
- `error.go` — package errors.
- `error_<name>.go` — a distinct error group when needed.

### Adapter packages

Start with a single `adapter` package. Move to technology-specific subpackages (such as `adapter/ent` or `adapter/echo`) when an adapter grows enough to benefit from independent encapsulation, navigation, or reuse.

In a shared `adapter` package, name files `<role>[_<component>][_<technology>].go`. Put the technology last and include it only when it distinguishes implementations (for example, `model_def.go`, `repo_def_ent.go`, `controller_def_echo.go`, `presenter_def_echo.go`).

In a technology-specific subpackage, omit the technology suffix (for example, `model_def.go`, `repo_def.go`, `controller_def.go`).

## Type conversion

- Prefer conversion functions in `converter_goverter.go`.
- Place hand-written conversion functions in `converter.go`.

## Validation

Follow [ADR-0005](adr/0005-validation-boundaries.md) for validation boundaries, TypeSpec/API contract ownership, `ozzo-validation` rule organization, generated DTO validation, and the separation of structural and domain invariants.

- Prefer validation methods in `validation_ozzo.go`.
- Place hand-written validation methods in `validation.go`.

## Query design

Keep operation parameters beside their contract or implementation until query types form a distinct group.

- Define static queries as constants in `query.go`.
- Build dynamic queries with functions in `query_squirrel.go`.

## Error handling

- Prefer sentinel errors in `error.go`.
- Wrap sentinel errors to add context.
- When wrapping an error in a core error, hide the underlying error.

## Wiring (DI)

- Keep dependencies pointing inward: core owns the ports; adapters implement them.
- Adapters may depend on the core packages whose ports they implement. Core packages must not import adapters.

## Code generation

- Generation is configured in `generation.yaml` and runs automatically.
- When renaming generated-code inputs, update generator configuration and regenerate outputs rather than editing generated code by hand.
- Name generated files consistently with their generator directive and output role. Keep generated and source files in sync when renaming.

## Serialization and deserialization (serde)

- Prefer serde functions in `serde_json.go`.
- Name serialization and deserialization files by their behavior, not as converters unless they actually convert between representations.
