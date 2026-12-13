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

## Operating mode

- Work through available repository APIs; do not require a local development environment.

## Naming

- When creating or changing names, apply structural naming rules (especially the two-part naming rule) before abbreviation and shortening rules.
- Prefer concise, meaningful names. Prefer two-part names built from short, clear terms whenever they preserve the full meaning.
- Prefer established clipped forms when their meaning is clear and unambiguous; prioritize clarity and precision over brevity.
- Name API operation-specific request and response models with the action and the resource or entity, followed by `Req` or `Resp` (for example, `CreateTypeDecReq` and `CreateTypeDecResp`). Do not omit the action just because it is implied by the namespace or endpoint; each request/response pair must identify the operation it belongs to.

## Coding

### Data type design

- Separate `Ref`, `Spec`, and `Rec` structures; use `Snap` optionally.
- Reuse common fields through embedding, especially fields from `Ref`.
- Initialize promoted fields directly in struct literals.
- Place persistence row models in `row.go` and domain models in `model.go` (or `model_<name>.go` when there are multiple models).

### Type conversion

- Prefer conversion functions in `converter_goverter.go`.
- Place hand-written conversion functions in `converter.go`.

### Validation

- Prefer validation methods in `validation_ozzo.go`.
- Place hand-written validation methods in `validation.go`.

### Query design

- Define static queries as constants in `query.go`.
- Build dynamic queries with functions in `query_squirrel.go`.

### Error handling

- Prefer sentinel errors in `error.go`.
- Wrap sentinel errors to add context.
- When wrapping an error in a core error, hide the underlying error.

### Code generation

- Generation is configured in `generation.yaml` and runs automatically.

### Serialization and deserialization (serde)

- Prefer serde functions in `serde_json.go`.

## Testing

### Test organization

- Put each test at the lowest level that can prove the behavior reliably.
- Use higher-level tests only for additional boundaries or risks; avoid repeating the same test cases across levels.

## Documentation

- Consult [Instruction standards](docs/instruction-standards.md) when writing or modifying agent instructions.
- Consult [Coding standards](docs/coding-standards.md) when writing or modifying code.
- Consult [Testing standards](docs/testing-standards.md) when writing or modifying tests.
