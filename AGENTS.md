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

## Coding

### Structure design

- Separate `Ref`, `Spec`, and `Rec` structures; use `Snap` optionally.
- Reuse common fields through embedding, especially fields from `Ref`.
- Initialize promoted fields directly in struct literals.
- Export only the API required by other packages; keep implementation details unexported.

### Type conversion

- Prefer conversion functions in `converter_goverter.go`.
- Place hand-written conversion functions in `converter.go`.

### Validation

- Prefer validation methods in `validation_ozzo.go`.
- Place hand-written validation methods in `validation.go`.

### Query design

- Define static queries as constants in `query.go`.
- Build dynamic queries with functions in `query_squirrel.go`.
- Define data models in `row.go`.

### Error design

- Prefer sentinel errors in `error.go`.
- Wrap sentinel errors to add context.
- When wrapping an error in a core error, hide the underlying error.

### Wiring

- Keep dependencies pointing inward: core owns the ports; adapters implement them.
- Core packages must not import adapters.

### Code generation

- Generation is configured in `generation.yaml` and runs automatically.

### Serialization and deserialization (serde)

- Name serialization and deserialization files by their behavior, not as converters unless they actually convert between representations.

## Testing

### Test design

- Put each assertion at the lowest test level that can prove the behavior reliably.
- Use higher-level tests only for additional boundaries or risks; avoid repeating the same input/output cases across levels.
- See [Testing standards](docs/testing-standards.md) for project-specific test-level guidance.

### Test organization

- Put each test function in its own `*_test.go` file, named after the behavior or scenario under test.

## Documentation

- Consult [Instruction standards](docs/instruction-standards.md) when writing or modifying agent instructions.
- Consult [Coding standards](docs/coding-standards.md) when writing or modifying code.
- Consult [Testing standards](docs/testing-standards.md) when writing or modifying tests.
