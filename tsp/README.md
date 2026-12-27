# Engine HTTP API contract

This directory is the source of truth for the HTTP API served by `go-engine`.
The OpenAPI document is generated into `openapi/openapi.yaml`; do not edit
that generated file by hand. The generation workflow also refreshes
`package-lock.json` from `package.json`.

## Generate

Requires Node.js 26.10.0. The repository's mise configuration installs Node.js,
Go, Task, and the Go code-generation tools:

```sh
mise install
mise run deps:install
mise run specs:generate
```

The `deps:install` task runs `npm ci` in this directory alongside downloading
Go modules. It installs the exact TypeSpec dependency versions from
`package-lock.json`.

The CI workflow installs dependencies once per job before running
`mise run specs:gate`.

## Generate the Go HTTP client and server

The Go HTTP boundary is generated from the emitted OpenAPI document with
Ogen. The generated transport package lives in
`internal/app/web/api/ogen`; application adapters implement its operation
interfaces, and the shared server is composed with the standard library
`net/http` server.

The `task sources:generate` task generates the Ogen transport package and
Goverter adapters from `openapi/openapi.yaml`. Integration and E2E tests instantiate the generated Ogen client directly.
The test harness contains fixtures and response-decoding helpers, not a
second HTTP client or compatibility DTO layer. There is no separate generated
test client or OpenAPI-codegen runtime.

Generated transport files must not contain handwritten business logic.
Implementations belong in the bounded-context adapters, which convert Ogen
transport DTOs to engine-owned application and domain types.

## Model organization

TypeSpec namespaces use `OrgLang` as the root and follow domain concepts:

- `OrgLang.Any` — shared scalars (`Symbol`, `Uniqsym`, `Identity`, `Revnum`, `Contkey`, and `Password`) and the shared `EvalSpec`
- `OrgLang.Any.Exec` — stable execution root pointers (`RootPtr`) and qualified execution references (`RootRef`)
- `OrgLang.Any.Desc` — Description aggregate identity and revision (`RootPtr`), plus namespace and expected revision (`RootRef`)
- `OrgLang.Any.Comm` — shared communication variable records, defined in `any/comm/var.tsp`
- `OrgLang.Any.Eval.VarSpec` — evaluation variable specification used when creating a pool execution
- `OrgLang.Agcy.Exec` — AgcyRoot identity snapshots, Password Cred metadata, and Session metadata
- `OrgLang` — action-first operation request/response models such as `CreateProcTermDeclReq`, `EditProcDescReq`, and `ModifyProcTypeDefReq`
- `OrgLang.Proc.Desc.Term` — declarative process term expressions
- `OrgLang.Proc.Exec.Term` — process execution term expressions
- `OrgLang.Proc.Exec` — process execution snapshots and steps
- `OrgLang.Proc.Desc.Type` — declarative process type expressions
- `OrgLang.Proc.Type` / `OrgLang.Proc.Term` — process type and term declarations, definitions, and snapshots; term declarations live in `Proc.Term.DeclSpec` / `DeclSnap`, and type definitions live in `Proc.Type.DefSpec` / `DefSnap`
- `OrgLang.Pool` — pool Description aggregate models
- `OrgLang.Pool.Desc.Term` — declarative pool term expressions
- `OrgLang.Pool.Exec.Term` — pool execution term expressions
- `OrgLang.Pool.Exec` — pool execution snapshots and steps
- `OrgLang.Pool.Desc.Type` — declarative pool type expressions
- `OrgLang.Pool.Type` / `OrgLang.Pool.Term` — pool type and term declarations, definitions, and snapshots; term declarations live in `Pool.Term.DeclSpec` / `DeclSnap`, and type definitions live in `Pool.Type.DefSpec` / `DefSnap`

The service is named `OrgLang Go Engine API`; `Engine` is not repeated as a namespace segment.
Description aggregate models live in `proc/desc/root.tsp` and `pool/desc/root.tsp`; execution root models (including `ExecSnap`) live in each context's `exec/root.tsp`, with step requests in `exec/step.tsp`. Declaration source files use `decl.tsp`; model identifiers remain `DeclSpec`/`DeclSnap`. `TypeSpec` and `TermSpec`, the aggregate declaration/definition change models, are defined in `proc/type.tsp` / `pool/type.tsp` and `proc/term.tsp` / `pool/term.tsp`, beside the corresponding model directories. The `type/decl.tsp` and `term/decl.tsp` files contain declaration-specific models such as `DeclSpec` and `DeclSnap`. Type definitions use `Type.DefSpec`/`DefSnap`. Declarative term expressions use `Proc.Desc.Term.ExprSpec` / `Pool.Desc.Term.ExprSpec`; execution expressions use `Proc.Exec.Term.ExprSpec` / `Pool.Exec.Term.ExprSpec`. Term declarations remain in `Term.DeclSpec` / `DeclSnap`.

## Expression polymorphism

The expression specifications are discriminated unions:
`Proc.Desc.Type.ExprSpec`, `Proc.Desc.Term.ExprSpec`, `Proc.Exec.Term.ExprSpec`,
`Pool.Desc.Type.ExprSpec`, `Pool.Desc.Term.ExprSpec`, and `Pool.Exec.Term.ExprSpec`. Each union has one model per variant and serializes
the variant discriminator inline as the `kind` property, without an extra
payload envelope. A request must contain exactly one variant; the `kind`
value identifies that variant. Variant models are deliberately distinct even
when their payload fields currently have the same shape.

These models describe the engine's process and pool expression variants
independently of any client implementation. Several JSON names are
intentionally normalized in the contract (for example `chnl_ph` → `comm_ph`,
`exp_vk` → `expr_ck`, `cont_es` → `cont_expr`, and `val_es` → `val_expr`).
HTTP adapters map these generated transport models to engine-owned types.

## Naming

`Any.Exec.RootPtr` identifies an execution aggregate by stable internal ID and revision. `Any.Exec.RootRef` identifies an execution by qualified name and expected revision. `Any.Desc.RootPtr` identifies a Description aggregate by stable internal ID and revision. `Any.Desc.RootRef` identifies a Description by namespace and expected revision. Use `RootPtr` for internal aggregate operations and responses; use `RootRef` at command boundaries where the caller supplies the qualified name or Description namespace plus expected revision. In serialized data models, the owning Description pointer is named `desc_ptr`; Description edit inputs that identify the target by namespace and expected revision use `desc_ref` (MCP). Type and Term snapshots carry `desc_ptr`, not `desc_ref`. Context-specific execution models remain grouped in their owning `Proc.Exec` and `Pool.Exec` namespaces. The HTTP resource paths use the common
term `executions` for both processes and pools. Nested collection
routes return arrays of references; nested `declaration` routes return one
declaration snapshot.

## Definition retrieval and extension

Type definition snapshots remain available at
`GET /api/v1/processes/types/{id}` and
`GET /api/v1/pools/types/{id}`.

The term definition subresource is consistent for processes and pools:

- `GET /api/v1/processes/{id}/definition` returns `Proc.Desc.Term.ExprSpec`.
- `PATCH /api/v1/processes/{id}/definition` accepts a `Proc.Desc.Term.ExprSpec`
  fragment and returns the updated `Any.Desc.RootPtr`.
- `GET /api/v1/pools/{id}/definition` returns `Pool.Desc.Term.ExprSpec`.
- `PATCH /api/v1/pools/{id}/definition` accepts a `Pool.Desc.Term.ExprSpec`
  fragment and returns the updated `Any.Desc.RootPtr`.

Both GET operations accept the optional `rn` revision query. Both PATCH
operations apply the supplied expression as an additive extension to the
existing term definition; they do not replace it.

Initial Term Definitions are created through the Description-scoped routes:

- `POST /api/v1/procs/descriptions/{descId}/term-definitions?rn={descRn}`
- `POST /api/v1/pools/descriptions/{descId}/term-definitions?rn={descRn}`

The request identifies an existing `term_id` and carries the matching
`Proc.Desc.Term.ExprSpec` or `Pool.Desc.Term.ExprSpec`. Creation is allowed
only when the Term belongs to the supplied Description and has no Definition;
a duplicate initialization returns `409 Conflict`. The expression tree,
root-expression attachment, and Description revision increment are committed
atomically. PATCH remains the separate additive-extension operation. Existing expression parts
cannot be removed or changed. The extension must be applied atomically: if
any part conflicts or violates expression constraints, the whole operation is
rejected. A successful extension advances the owning Description's `DescRN`
exactly once; it does not create a separate Term revision.

Type definitions remain separate resources, retrieved through
`GET /api/v1/processes/types/{id}` and `GET /api/v1/pools/types/{id}`.
There are no type-definition `/definition` subresources or PUT operations
in this contract.

## Response conventions

POST operations that create a resource return `201 Created` with the created
entity ID together with its owning Description reference rather than an
entity-specific reference type. Description creation returns its aggregate `RootPtr`; execution creation returns its execution `RootPtr`. Description submission is command-style and returns `201` without
a body. PATCH extension operations return `200 OK` with the new reference.
Read operations return the requested snapshot, expression, or `RootPtr` collection.
Command-style operations that do not create a distinct resource return an
empty `200 OK` or `204 No Content` response as specified by the operation.

## Revision query

Single-resource retrieval operations that expose revisioned data accept an
optional `rn` query parameter. For Term Definition retrieval, `rn` is the
owning Description's `DescRN`. When omitted, the current expression is
returned. Historical Description snapshots are not persisted, so a supplied
`rn` can identify only the current revision.

Creating a Type Definition requires the expected Description revision in the
required `rn` query parameter. The operation applies the Type Definition only
if that revision is still current; a stale revision is rejected with
`409 Conflict`.


## Error responses

Runtime HTTP errors use RFC 9457 Problem Details and the
`application/problem+json` media type. `ProblemDetailsResp` documents the
shared error payload shape. The `diagnostics` extension is omitted unless
application configuration explicitly enables HTTP diagnostic mode. Its span
`parentIndex` refers to an entry in the same diagnostics array; trace and span
IDs are not public fields.

Errors are emitted by the shared Ogen error handler, preserving the existing
successful-response handler signatures.


## AgcyRoot identity and authentication

AgcyRoot represents one human identity and reuses the shared `Any.Exec.RootPtr`
for its stable identity and optimistic-concurrency revision. Creds and Sessions
are child entities governed by that same revision. `AgcySN` is the globally
unique symbolic name of an identity; `CredSN` identifies a Cred within one
AgcyRoot.

- `PUT /api/v1/agencies` creates an identity and its initial Creds; the server generates the identity ID and initial revision.
- `PUT /api/v1/agencies/{agencyID}?rn={agencyRN}` adds or updates Creds. Creds omitted from the request remain unchanged.
- `GET /api/v1/agencies/{agencyID}` returns the AgcyRoot and non-secret Cred metadata.
- `POST /api/v1/agencies/{agencyID}/sessions?rn={agencyRN}` verifies the selected Cred and creates an indefinite Session.

The request/response models are `AgcyEditReq/Resp`,
`AgcyRetrieveReq/Resp`, and `AgcyAuthReq/Resp`. Passwords are accepted only
as request secrets over HTTPS and hashed with Argon2id. Session tokens are
opaque 256-bit bearer secrets: the raw token is returned once, while the
domain record stores only its SHA-256 hash. Never log passwords or bearer
tokens. Stale `rn` values are rejected with `409 Conflict`; invalid
credentials are rejected with `401 Unauthorized`. Sessions do not expire and
cannot be revoked in the initial model. Session authentication identifies the
AgcyRoot; it does not itself authorize access to resources or actions.
