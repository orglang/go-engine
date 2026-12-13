# Coding Standards

These standards apply to Go source code in this repository. They complement the architecture decisions documented in [ADRs](adr/).

## Naming

- Prefer concise, meaningful names. Prefer two-part names built from short, clear terms for types, fields, variables, and parameters whenever possible (for example, `TermDef`, `TypeDef`, `TermExpr`, `type_name`, and `type_expr`).
- Prefer established abbreviations and clipped forms over longer terms when their meaning is clear and unambiguous (for example, `config` for `configuration`, `repo` for `repository`, `param` for `parameter`, and `ptr` for `pointer`).
- Keep names as short as possible without sacrificing clarity or precision.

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

### Struct literals and embedding

When a struct embeds another struct, initialize promoted fields directly in the outer composite literal. Do not set the embedded field to a nested struct literal or pass the embedded value as a whole when its fields can be assigned directly.

For example, prefer `Record{RootRef: root, TypeID: id}` over `Record{TypeRef: TypeRef{RootRef: root, TypeID: id}}`. If values come from an existing embedded value, assign each promoted field explicitly (for example, `RootRef: ref.RootRef, TypeID: ref.TypeID`). Apply this consistently in production code and tests; generated files must be changed through their generator.

### Adapter packages

Start with a single `adapter` package. Move to technology-specific subpackages (such as `adapter/pgx` or `adapter/echo`) when an adapter grows enough to benefit from independent encapsulation, navigation, or reuse.

In a shared `adapter` package, name files `<role>[_<component>][_<technology>].go`. Put the technology last and include it only when it distinguishes implementations (for example, `model_def.go`, `repo_def_pgx.go`, `controller_def_echo.go`, `presenter_def_echo.go`).

In a technology-specific subpackage, omit the technology suffix (for example, `model_def.go`, `repo_def.go`, `controller_def.go`).

## Validation

Follow [ADR-0005](adr/0005-validation-boundaries.md) for validation boundaries, TypeSpec/API contract ownership, `ozzo-validation` rule organization, generated DTO validation, and the separation of structural and domain invariants.

## Query design

Keep operation parameters beside their contract or implementation until query types form a distinct group.

### SQL and query files

Keep fixed SQL statements as named constants in `query.go`. Use `query_squirrel.go` only when query structure is genuinely dynamic (for example, optional predicates, conditional joins, or dynamic ordering); do not introduce a builder for static statements. Keep query arguments parameterized and preserve the owning repository's transaction boundary.

## Wiring (DI)

Keep dependencies pointing inward: core owns the ports; adapters implement them. Adapters may depend on the core packages whose ports they implement; core packages must not import adapters.

## Code generation

- When renaming generated-code inputs, update generator configuration and regenerate outputs rather than editing generated code by hand.
- Name generated files consistently with their generator directive and output role. Keep generated and source files in sync when renaming.

## Serialization and deserialization (serde)

Name serialization and deserialization files by their behavior, not as converters unless they actually convert between representations.
