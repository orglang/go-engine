# ADR-0006 — Conversion conventions

**Status:** Proposed for acceptance  
**Scope:** Domain Value Objects, Core models, adapters, persistence/API representations, generated converters, and test-support code.

## Context

The repository has several conversion paths between domain Value Objects, Core models, SQL/Ent records, OpenAPI models, and canonical content-key inputs. Their current behavior is not fully consistent: ownership boundaries vary, some malformed inputs cause panics, nullable values have field-specific behavior that is not always explicit, map-to-slice conversions can be nondeterministic, and some slice-to-map conversions silently overwrite duplicate keys.

The purpose of this ADR is to establish conventions for ownership, failure behavior, nullability, collection semantics, determinism, naming, and generated code.

## Decisions

### 1. Conversion ownership

- **Core owns conversions between its domain Value Objects and native scalar representations.** Examples: `identity.ADT ↔ string`, `seqnum.ADT ↔ int64`.
- **Adapters own conversions between Core/domain models and external representations**, including SQL and nullable SQL types, Ent/persistence records, OpenAPI DTOs, and other infrastructure-specific types.
- Core must not import adapter or infrastructure packages.
- Conversion to a canonical model used for content-key construction is a Core-owned conversion, not a separate ownership category.
- Canonical content-key models must have an explicit owner. Put shared canonical models in a dedicated Core package (for example, `contkey/core`) only when they are genuinely shared; otherwise keep them in the owning bounded context.
- A matching `adapter` package is needed only when there are external representations to convert.
- Do not introduce generic ADT-to-ADT converters without a concrete semantic need. Prefer a scalar intermediate representation when it faithfully represents the conversion; model domain transformations as explicit domain operations.

### 2. Errors and malformed input

- Converters must not panic.
- Invalid input, unknown discriminators/variants, missing required union members, malformed external structures, unresolved references, and duplicate keys must be reported as returned errors.
- Check nil pointers/references before dereferencing them.
- Errors must retain useful context (operation, variant/kind, identifier/key, and nested path where practical).
- This rule applies equally to handwritten and generated converters. Generated behavior must be corrected through generator inputs/configuration and regeneration, not by editing generated output.

### 3. Nullability

- Adapters own SQL `NULL` handling and define the mapping at the individual field boundary.
- If absence has domain meaning, Core must represent it with a domain-owned type/value, not an infrastructure type such as `sql.NullString`.
- Do not implicitly equate SQL NULL, absent, nil, empty, and zero-value. Each adapter field must have an explicit policy.
- Existing differences between ADTs' SQL adapters are not a reason to force one universal NULL policy; document and test each field's intended mapping.

### 4. Collection semantics

The Go representation (`slice`, `map`, array) does not determine domain semantics. **Default: collection order is not semantically significant**, unless the domain contract explicitly says otherwise.

#### Ordered sequence
- Position is meaningful.
- Preserve order through conversions, persistence/serialization, and content-key inputs.
- Do not sort.
- Duplicates are allowed unless the domain contract forbids them.
- Content identity is order-sensitive.

#### Unordered set
- Membership matters; order and multiplicity do not.
- Reject duplicates at the validation/domain boundary; do not silently deduplicate.
- Sort by a stable canonical element key at content-key and observable/persisted slice boundaries.
- Content identity is permutation-invariant.

#### Unordered multiset (bag)
- Membership and multiplicity matter; order does not.
- Preserve duplicates.
- Sort by a stable canonical element key at content-key and observable/persisted slice boundaries; repeated equal elements remain repeated.
- Content identity is permutation-invariant but multiplicity-sensitive.

#### Map / keyed collection
- Keys define association; iteration order is not semantic.
- Map-to-map conversions need no sorting solely for determinism.
- When materializing a map as a slice or another order-sensitive representation, sort by a stable key.
- Slice-to-map conversions must detect duplicate keys and return contextual errors; never silently use last-write-wins behavior.

#### Boundaries and unknown semantics
- Ordinary in-memory conversions preserve source semantics; do not sort every slice.
- Normalize unordered collections when representation order becomes observable or affects identity: content-key construction, persisted/API/serialized slices, or deterministic output.
- Do not conflate nil, empty, absent, or zero-value collections unless the domain contract explicitly equates them.
- If semantics are unknown, do not introduce a potentially destructive sort. Preserve current behavior and record the open contract question.
- Generated converters follow these rules through generator inputs/configuration; generated files are not edited manually.

#### Confirmed field classifications
- Ordered: `proc/termdef.ExprLinkSpec.Ys`, `proc/termdef.ExprCallSpec.ValChnlPHs`, `proc/termdef.ExprSpawnSpec.NewChnlPHs`.
- Unordered: `pool/termdef.ExprSpawnSpec.ProcExecQNs`.
- `ProcQNs` in process/pool typedef `PlusSpec` and `WithSpec` is a set of unique qualified names: reject duplicates at DSL/API/domain validation boundaries; converters must not silently deduplicate.
- Existing explicit ordered behavior: `pool/execcomm/core/model.go` `CommSnap.Acts`; `NextAct()` consumes the first element, so position is semantically meaningful.

### 5. Determinism and content keys

- Determinism is required wherever order is observable or affects output/identity; do not add sorting to every ordinary conversion without reason.
- Canonicalization and content-key generation must be deterministic.
- Equivalent unordered sets/multisets must produce identical canonical representations/content keys regardless of input/map iteration order.
- Ordered sequences must retain order in canonical inputs; changing element order may change the content key.
- Stable map-to-slice ordering is required at persistence/API/serialization boundaries.
- `contkey.Compose` already sorts component keys, so callers do not need to pre-sort solely to make that composition permutation-invariant. This does not make separately persisted or exposed slice representations canonical; those still require stable ordering.

### 6. Package layout and naming

- Align `symbol` and `uniqsym` with the `<adt>/core` + `<adt>/adapter` structure.
- Put Core-owned scalar conversions in `core`; keep SQL/other external representation conversions in `adapter`.
- Use representation/direction names such as `ConvertFromString` / `ConvertToString` and `ConvertFromNullString` / `ConvertToNullString`.
- Do not add `Core` / `Adapter` prefixes when package context already makes the context clear.

### 7. Test-support and harness code

- Apply the same ownership, error, nullability, collection, determinism, and duplicate rules to test-support converters and test models.
- Domain-value builders/fixtures belong with Core tests; external DTO and persistence-record builders belong with adapter tests.
- Infrastructure harness configuration and HTTP transport assertion models remain in the test/integration layer.
- Do not create generic test converters that bypass production boundaries or silently normalize data.
- Test-generated artifacts must be traced to their inputs and generation workflow, not hand-edited.

## Consequences

- Some conversion APIs will change to return errors where they currently panic or silently overwrite.
- Validation boundaries will reject duplicate set members and duplicate keys rather than normalize malformed input.
- Unordered collections may acquire stable serialized/persisted slice ordering. No backward-compatibility constraint is required for adopting the agreed canonical ordering/content-key behavior.
- Ordered fields retain their existing positional semantics and must not be sorted.
- SQL NULL behavior remains field-specific but becomes explicit and tested.
- Generated converters may require source/configuration changes followed by the repository's full generation workflow.

## Implementation checklist

### Ownership and layout
- [ ] Move `symbol` and `uniqsym` scalar converters into `core`; keep external converters in `adapter`.
- [ ] Align converter names with representation/direction naming.
- [ ] Verify no Core package imports adapter/infrastructure packages.
- [ ] Assign explicit ownership to every canonical content-key model.

### Panic/error safety
- [ ] Replace panic paths in `execvar`, `execeval`, `proc/typedef`, `pool/typedef`, `proc/termdef`, `pool/termdef`, and `commact` converters with contextual errors.
- [ ] Validate nil union members, recursive children, Ent references, state IDs, and discriminator/kind values before dereference/use.
- [ ] Make handwritten and generated conversion paths follow the same error contract.

### Nullability
- [ ] Record the intended NULL/absence/zero/empty policy for each SQL adapter field.
- [ ] Add field-level tests for valid and invalid nullable values, including zero and empty values where distinct.

### Collections and determinism
- [ ] Reject duplicate `ProcQNs` at DSL and API/domain validation boundaries.
- [ ] Reject duplicate channel-placeholder keys in `ConvertRecsToRecMap`, `DataToStructMap`, `DataToLinearMap`, and `ExtractExprCKs`; audit their call sites for error propagation.
- [ ] Canonically sort unordered `pool/termdef.ExprSpawnSpec.ProcExecQNs` at content-key and observable/persisted slice boundaries.
- [ ] Make `execvar` map-to-slice conversions stable by channel placeholder.
- [ ] Make process typedef Ent state/choice slice generation stable by canonical qualified-name label.
- [ ] Make process execution `CaseRec.Branches` map-to-slice conversion stable by label wherever a slice is emitted.
- [ ] Preserve order for the three confirmed ordered process term-definition fields in every conversion, persistence representation, and content-key input.
- [ ] Add tests proving ordered-field permutations affect content keys and unordered-field permutations do not.
- [ ] Add duplicate-key rejection tests and stable map-to-slice output tests.
- [ ] Keep map-to-map conversions unsorted unless a later boundary requires canonical ordering.

### Tests and generated workflow
- [ ] Add table-driven negative tests for unknown variants/discriminators, nil/missing nested members, malformed persisted trees, unresolved references, and duplicate state IDs.
- [ ] Add ProcQNs duplicate tests for DSL and API validation.
- [ ] Add round-trip, NULL/absence, ordered/unordered, multiplicity, and determinism tests at the relevant Core/adapter boundaries.
- [ ] Add the missing test-support/harness coverage identified in the test-support audit; keep test-only models in their appropriate layers.
- [ ] Update Goverter inputs/configuration and regenerate; do not hand-edit generated files.
- [ ] Run `task sources:generate`, formatting, and `task sources:gate`; inspect generated diffs and run the relevant Go tests/lint.
- [ ] Link the accepted ADR from the repository documentation and close the issue acceptance criteria only after the implementation and verification are complete.

## Audit items that must be resolved during implementation

The audit identified concrete sites requiring fixes/tests, including:
- `internal/adt/uniqsym/converter.go`: panic on empty value in `ConvertToString`.
- `internal/adt/execvar/core/converter.go` and adapter map converters: duplicate-key overwrite behavior.
- `internal/pool/execeval/core/converter.go`: duplicate channel-placeholder overwrite in `ExtractExprCKs`.
- `internal/proc/execeval/adapter/expr_converter.go`, `internal/pool/execeval/adapter/expr_converter.go`, process/pool typedef and termdef converters: unknown variants and/or nil nested members can panic.
- `internal/proc/typedef/adapter/expr_converter_ent.go` and pool counterpart: missing/duplicate state references and nondeterministic map-to-slice traversal.
- `internal/adt/execvar/adapter/converter.go`: nondeterministic map-to-slice conversion.
- `internal/proc/execeval/adapter/expr_converter.go`: sort map-derived branches consistently when emitting slices.
- Test coverage gaps listed in the test-support audit comments above.

**No source files have been changed as part of this ADR consolidation.**
