# Testing standards

Tests are organized by the behavior they prove, not by a requirement to repeat every scenario at every layer.

## Unit tests

- Test domain behavior and invariants in `core` packages without HTTP, database, or dependency-injection infrastructure.
- Test adapters in isolation when the behavior belongs to the adapter: request validation, DTO conversion, expression conversion, serialization, and HTTP status mapping.
- Prefer small fakes or stubs for ports when testing application services. Assert the service's decisions and interactions, not the implementation details of the fake.
- Cover each supported expression variant and malformed input at the conversion/validation boundary where it is interpreted.
- Keep tests deterministic; do not use sleeps, network services, or a real database for ordinary unit tests.

## Integration tests

- Integration tests are selective, not mandatory for every repository or change.
- Use a real PostgreSQL database only when correctness depends on PostgreSQL behavior that a unit test or a lightweight fake cannot faithfully establish. Examples include SQL constraints, query semantics, transaction commit/rollback, and concurrent updates guarded by database state.
- Do not add integration tests merely to prove that PostgreSQL or Ent works, or duplicate unit-test cases against a real database without a distinct risk being covered.
- Prefer testing a small number of representative persistence and transaction scenarios over exhaustively repeating domain and conversion cases.
- Reuse the repository's existing integration-test harness and test utilities; do not introduce a second database lifecycle mechanism.

## End-to-end tests

- Use E2E tests for a small number of important externally observable workflows across the public HTTP API and application wiring.
- Assert the public contract: routes, status codes, response shape, and the important lifecycle outcome.
- Do not use E2E tests as a substitute for focused unit tests or to enumerate every validation error and expression variant.

## Choosing the level

- Put each assertion at the lowest level that can prove the relevant behavior reliably.
- Add a test at a higher level only when it covers an additional boundary or risk, such as generated routing, serialization, persistence semantics, or cross-component lifecycle behavior.
- Avoid testing the same input/output matrix at multiple levels. A higher-level test should cover a representative workflow, not repeat all lower-level cases.
- For shared Proc and Pool behavior, cover common invariants in both bounded contexts where their implementations can diverge. Keep context-specific behavior and differences explicit rather than forcing artificial symmetry.
- For transaction atomicity, test rollback or concurrency against PostgreSQL only when the guarantee depends on actual database transaction/isolation behavior. Otherwise, test orchestration and failure handling with a fake transactor/repository.

## Test file organization

- Put each test function in its own `*_test.go` file. Name the file after the behavior or scenario under test; keep shared test infrastructure in `main_test.go` when it is package-wide.
