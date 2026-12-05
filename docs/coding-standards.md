# Coding Standards

These standards apply to Go source code in this repository. They complement the architecture decisions documented in [ADRs](adr/).

## Structure design

### Core packages

Each ADT at `internal/adt/<name>` has a dedicated `core` package that owns its public domain model and invariants, with adapters in the sibling `adapter` package.

Do not introduce `core/model` or `core/service` subpackages merely to split files. Create a subpackage only when it establishes a real API, encapsulation, or dependency boundary.

- Export only the API required by other packages: public domain models, ports/contracts, public operation input/output types, services, and required constructors.
- Keep scenario implementation details, helpers, intermediate types, and internal conversions unexported.
- Do not export symbols solely to make tests easier.
- If an adapter needs an internal core type, first verify whether that type belongs in the core contract and whether the package boundary is correct.

Use the package path for the component name in core filenames. Name files by responsibility:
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

- Keep adapter implementations, internal types, and helpers unexported by default.
- Export only what the composition root or another package needs to assemble the application.
- Do not expose implementation details for consistency's sake or hypothetical reuse.

Use established project vocabulary and avoid unexplained abbreviations. Use `repo` rather than `repository`, `converter` rather than `conversion`, and `wirer` rather than `di`. Do not mechanically expand established, unambiguous names such as `tx`, `dto`, or `api`.

Use agent nouns (`-er`, `-or`) for components that perform an operation (for example, `converter`, `parser`, or `serializer`). Use action or process nouns (`-tion`, `-ing`) for the operation or its logic (for example, `validation`, `serialization`, or `parsing`). Choose the term that matches the file's responsibility; do not force artificial pairs or apply suffixes mechanically.

### File boundaries

Choose file boundaries by cohesive responsibility and by what is likely to change together, not by mechanically matching one file to one type.

- Split a file when it combines independently understandable responsibilities that can be navigated, changed, or tested separately (for example: model declarations, conversion, persistence, serialization, and validation).
- Keep closely related types, methods, and small helpers together. Do not split solely because a file is long or because it contains several types.
- Keep each domain model and each public service operation in its own file. Keep private helpers beside the implementation they support; small, tightly related types may remain together.
- Name persistence models, converters, and repositories separately when they represent distinct responsibilities. Avoid vague suffixes such as `ds` when the file is actually a model, converter, or repository.

## Query design

Keep operation parameters beside their contract or implementation until query types form a distinct group.

- Define static queries as constants in `query.go`.
- Build dynamic queries with functions in `query_squirrel.go`.
- Define data models in `row.go`.

## Type conversion

- Prefer conversion functions in `converter_goverter.go`.
- Place hand-written conversion functions in `converter.go`.

## Validation

Follow [ADR-0005](adr/0005-validation-boundaries.md) for validation boundaries, TypeSpec/API contract ownership, `ozzo-validation` rule organization, generated DTO validation, and the separation of structural and domain invariants.

- Prefer validation methods in `validation_ozzo.go`.
- Place hand-written validation methods in `validation.go`.

## Error design

- Prefer sentinel errors in `error.go`.
- Wrap sentinel errors to add context.
- When wrapping an error in a core error, hide the underlying error.

## Wiring

- Keep dependencies pointing inward: core owns the ports; adapters implement them.
- Adapters may depend on the core packages whose ports they implement. Core packages must not import adapters.

## Code generation

- Generation is configured in `generation.yaml` and runs automatically.
- When renaming generated-code inputs, update generator configuration and regenerate outputs rather than editing generated code by hand.
- Name generated files consistently with their generator directive and output role. Keep generated and source files in sync when renaming.

## Serialization and deserialization (serde)

Name serialization and deserialization files by their behavior (for example, `serde_json.go`), not as converters unless they actually convert between representations.
