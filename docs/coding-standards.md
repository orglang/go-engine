# Coding Standards

These standards apply to Go source code in this repository. They complement the architecture decisions documented in [ADRs](adr/).

## Naming

- Name a file for its primary responsibility, not merely for the types it happens to contain.
- Avoid local or unexplained abbreviations. Use established project vocabulary consistently.
- Include a technology name only when it distinguishes concrete implementations of the same responsibility.
- In a shared `adapter` package, order filename parts as **component → role → technology**; omit the component when the package already makes it clear (for example, `expr_model.go`, `expr_repo_ent.go`, `user_controller_echo.go`, `user_presenter_echo.go`). Put the technology last, and include it only when it distinguishes implementations of the same responsibility.
- When a technology-specific subpackage is justified, the package name already identifies the technology; omit it from filenames inside that package.
- Use `repo` rather than `repository`, `converter` rather than `conversion`, and `wirer` rather than `di`.
- Use agent nouns (`-er`, `-or`) for components that perform an operation (for example, `converter`, `parser`, or `serializer`). Use action or process nouns (`-tion`, `-ing`) for the operation or its logic (for example, `validation`, `serialization`, or `parsing`). Choose the term that matches the file's responsibility; do not force artificial pairs or apply suffixes mechanically.
- Name generated files consistently with their generator directive and output role. Keep generated and source files in sync when renaming.

Do not mechanically expand every short name. A short name is appropriate when it is established and unambiguous in its package (for example, `tx`, `dto`, or `api`). The package context should make the responsibility clear.

## Core file organization

Do not create a `core.go` file whose only purpose is to repeat the package name. Group core files by responsibility:

- `contract.go` — ports, interfaces, and types directly associated with those contracts.
- `model.go` — the package's primary domain model when the package path already identifies the component.
- `<name>_model.go` — an additional, distinct domain model when the same package contains multiple models and the name is needed to distinguish them (for example, `expr_model.go` alongside `model.go`).
- `service.go` — service type and constructor.
- `service_<operation>.go` — implementation of one public service operation (for example, `service_create.go`).
- `converter.go` — core conversions when they form a distinct responsibility.
- `error.go` — errors belonging to the package. The package path already supplies the component/domain context, so do not repeat it in the filename.
- `<name>_error.go` — only when one package contains multiple independently meaningful groups of errors and the name is needed to distinguish them (for example, `expr_error.go` alongside `error.go`).

Use the same responsibility-first order in core and adapters: component or operation first, role second. In core packages, rely on the package path for the component name instead of repeating it in filenames. Keep package-wide names such as `contract.go`, `service.go`, and `error.go`. Use a component prefix only when needed to distinguish another responsibility or model in the same package. Keep each domain model and each public service operation in its own file, even when small. Put the role before the operation in service filenames (`service_create.go`, `service_modify.go`). Methods of one type may be declared across files in the same package. Keep private helpers beside the implementation they support; small, tightly related types may remain together.

Do not introduce `core/model` or `core/service` subpackages merely to split files. Create a subpackage only when it establishes a real API, encapsulation, or dependency boundary. Do not add a speculative `query.go`; keep operation parameters beside their contract or implementation until query types form a distinct group.

## Adapter file organization

Start with a single `adapter` package and responsibility-first filenames, appending technology when needed:

```text
adapter/
├── repo_ent.go
├── expr_repo_ent.go
├── model_ent.go
├── controller_echo.go
├── user_controller_echo.go
├── presenter_echo.go
├── user_presenter_echo.go
├── converter_goverter.go
└── wirer_do.go
```

Move to technology-specific subpackages (such as `adapter/ent` or `adapter/echo`) when an adapter grows enough to benefit from independent encapsulation, navigation, or reuse. In such a package, use responsibility-based names such as `definition_model.go`, `create_repo.go`, and `user_controller.go`; do not repeat the technology suffix.

Keep each adapter model (DTOs, request/response structures, view models) and each public adapter operation in its own file. Closely related helpers may stay beside the implementation. A directory is not automatically a package boundary: subpackages have separate visibility and imports.

Adapters may depend on the core packages whose ports they implement. Core packages must not import adapters.

## File boundaries

Choose file boundaries by cohesive responsibility and by what is likely to change together, not by mechanically matching one file to one type.

- Split a file when it combines independently understandable responsibilities that can be navigated, changed, or tested separately (for example: model declarations, conversion, persistence, serialization, and validation).
- Keep closely related types, methods, and small helpers together. Do not split solely because a file is long or because it contains several types.
- In a shared adapter package, use **`[<component>_]<role>[_<technology>].go`**. Keep the component (when needed) and role first; append a technology only when it distinguishes a concrete implementation (for example, `expr_model.go`, `expr_converter.go`, `expr_repo_ent.go`, `expr_model_ent.go`, and `expr_converter_goverter.go`). This keeps the filename readable by responsibility before implementation detail.
- Name persistence models, converters, and repositories separately when they represent distinct responsibilities. Avoid vague suffixes such as `ds` when the file is actually a model, converter, or repository.
- In core packages, rely on the package path for the component name instead of repeating it in filenames. Use role-only names such as `model.go` and `error.go` when the package path makes the component clear; add a component prefix (for example, `expr_model.go` or `expr_error.go`) only when needed to distinguish another responsibility or group in the same package. Keep package-wide names such as `contract.go` and `service.go`. Name serialization and validation by their behavior (for example, `expr_json.go` and `expr_validation.go`), not as converters unless they actually convert between representations.

## Visibility

Go has no private or public files. Visibility is determined by identifier capitalization and package boundaries, not filenames.

### Core

- Export only the API required by other packages to use the capability: public domain models, ports/contracts, public operation input/output types, services, and required constructors.
- Keep scenario implementation details, helpers, intermediate types, and internal conversions unexported.
- Do not export symbols solely to make tests easier.
- If an adapter needs an internal core type, first verify whether that type belongs in the core contract and whether the package boundary is correct.

### Adapter

- Keep adapter implementations, internal types, and helpers unexported by default.
- Export only what the composition root or another package needs to assemble the application.
- Do not expose implementation details for consistency's sake or hypothetical reuse.

## Dependency and change discipline

- Keep dependencies pointing inward: core owns the ports; adapters implement them.
- Do not change architecture or public APIs merely to make filenames uniform.
- Do not retain obsolete files or create formal replacements for integrations that have been removed. Name a composition file by its responsibility followed by the technology when that distinction is useful (for example, `wirer_do.go`); do not introduce a technology-named wiring file for a framework that is no longer used.
- When renaming generated-code inputs, update generator configuration and regenerate outputs rather than editing generated code by hand.
- Prefer small, behavior-preserving renames. Run `gofmt`, the affected module's tests, and the relevant build/CI checks after changes.

## Generated DTO validation

- Treat generated DTOs as the transport contract; do not introduce parallel VO/VP types that merely duplicate a DTO to attach validation rules or carry the same data.
- Express public API constraints in TypeSpec. Use named reusable `scalar` types with decorators for recurring constrained strings (for example, `Symbol` and `Uniqsym`) rather than repeating decorator sets on individual properties. Keep TypeSpec as the source of truth for the API schema.
- Add explicit handwritten runtime validation for API request DTOs at the HTTP boundary, even when generated binding also checks some schema constraints. Do not make the presence of these checks conditional on generated-code behavior. Prefer a handwritten `Validate() error` method on the generated DTO when its Go package is owned by this repository and can contain handwritten files. Put the method in a separate, non-generated file in the same package (for example, `validation.go`); never edit generated files.
- Define reusable ozzo rule sets beside the Value Object that owns the constraint, following the `go-sdk` pattern. Expose package-level slices such as `Optional` and `Required` (and conditional variants where needed). DTO `Validate() error` methods should compose those rules with `validation.ValidateStruct`; do not add `Validate()` methods to Value Objects solely to wrap their rule slices or copy the rules into DTO packages.
- Validating constructors may be used when construction itself must guarantee an intrinsic invariant of a Value Object or domain type. Do not make them the universal validation mechanism or use them as a replacement for API-boundary validation: request validation may need to collect multiple field errors, and some constraints belong to the API contract or depend on application state. When both constructors and DTO validation enforce the same value constraint, they must reuse the same rule specification.
- Use ozzo-validation for Value Object and structural validation where it improves clarity; keep core/application business operations independent of the validation library. Keep Go rule slices beside their Value Objects and compose them in DTO validation. TypeSpec describes the public API schema; Go rule slices provide reusable runtime checks in Go. This overlap is intentional: do not generate or derive the Go rules from a particular API generator, and do not omit runtime checks merely because generated binding may perform equivalent checks.
- Keep TypeSpec decorators and corresponding Go rules aligned. When a constraint changes, update both representations and cover valid, invalid, and boundary values in tests. This is deliberate cross-language duplication; avoid additional copies of the Go rule definitions.
- If the generated DTO package is external, generated into a package that must remain generated-only, or otherwise cannot safely host handwritten files, validate the DTO in the owning adapter with a focused function. Do not create a duplicate VP type just to obtain a `Validate()` method.
- Keep state-dependent checks and domain invariants in core. Adapter validation must not become the only enforcement point for domain rules.
- Do not rely on generated binding as the runtime enforcement mechanism for the API contract. Explicit boundary validation is required and remains stable regardless of which checks a particular generator version happens to perform.
- Name handwritten validation files `validation.go` (or a domain-specific `<name>_validation.go` when needed); do not lead with the validator library name.
- Validate a request after binding and before converting it to engine-owned models or invoking an application operation.
- Keep converters focused on conversion. Core operations must independently enforce state-dependent invariants even when an adapter performs an early check.
- Use package-level reusable rule slices next to their Value Objects and table-driven tests for valid, invalid, and boundary values. Cover conditional branches and nested collections where applicable.

See [ADR-0005](adr/0005-validation-boundaries.md) for the validation boundaries and rationale.
