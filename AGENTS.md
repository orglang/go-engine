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

### Naming

- Name files by responsibility.
- Use established project vocabulary and avoid unexplained abbreviations.
- Include technology in filenames only when it distinguishes implementations.

### Structure design

- Separate `Ref`, `Spec`, and `Rec` structures; use `Snap` optionally.
- Reuse common fields through embedding, especially fields from `Ref`.
- Initialize promoted fields directly in struct literals.

### File organization

- Organize files by responsibility.
- Keep core files package-oriented and adapter files responsibility-first.
- Split files when responsibilities can be understood and changed independently.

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

### Visibility

- Export only the API required by other packages.
- Keep implementation details unexported.

### Wiring

- Keep dependencies pointing inward: core owns the ports; adapters implement them.
- Core packages must not import adapters.

### Code generation

- Generation is configured in `generation.yaml` and runs automatically.

## Testing

### Unit tests

- Test domain behavior in core packages without HTTP, database, or dependency-injection infrastructure.
- Test adapter behavior in isolation.
- Prefer small fakes or stubs for application-service ports.
- Keep unit tests deterministic; do not use network services or a real database.

### Integration tests

- Put integration tests in `test/it` and reuse its shared harness.
- Use real PostgreSQL only when correctness depends on database behavior that fakes cannot establish.

### End-to-end tests

- Put end-to-end tests in `test/e2e`.
- Cover important externally observable workflows through the public HTTP API.

### Choosing the test level

- Put each assertion at the lowest level that can prove the behavior reliably.
- Add higher-level coverage only for additional boundaries or risks.
- Avoid repeating the same input/output cases at multiple levels.

### Test file organization

- Put each test function in its own `*_test.go` file.
- Name the file after the behavior or scenario under test.

## Documentation

- Consult [Instruction standards](docs/instruction-standards.md) when writing or modifying agent instructions.
- Consult [Coding standards](docs/coding-standards.md) when writing or modifying code.
- Consult [Testing standards](docs/testing-standards.md) when writing or modifying tests.
