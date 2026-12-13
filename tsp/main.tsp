import "@typespec/http";
import "@typespec/openapi3";
import "@typespec/openapi";

import "./models/any/identifiers.tsp";
import "./models/any/term/var.tsp";
import "./models/any/type/var.tsp";
import "./models/any/exec/root.tsp";
import "./models/any/desc/root.tsp";
import "./models/any/imp/var.tsp";
import "./models/proc/desc/root.tsp";
import "./models/pool/desc/root.tsp";
import "./models/any/comm/var.tsp";
import "./models/any/eval.tsp";
import "./models/proc/type/expr.tsp";
import "./models/proc/type/decl.tsp";
import "./models/proc/type.tsp";
import "./models/proc/type/def.tsp";
import "./models/proc/term.tsp";
import "./models/proc/term/expr.tsp";
import "./models/proc/term/def.tsp";
import "./models/proc/term/decl.tsp";
import "./models/proc/exec/root.tsp";
import "./models/proc/exec/step.tsp";
import "./models/pool/type/expr.tsp";
import "./models/pool/type/decl.tsp";
import "./models/pool/type.tsp";
import "./models/pool/type/def.tsp";
import "./models/pool/term.tsp";
import "./models/pool/term/expr.tsp";
import "./models/pool/term/def.tsp";
import "./models/pool/term/decl.tsp";
import "./models/pool/exec/root.tsp";
import "./models/pool/exec/step.tsp";

using TypeSpec.Http;
using TypeSpec.OpenAPI;

@service(#{ title: "OrgLang Go Engine API" })
@server("http://localhost:8080", "Local development server")
@route("/api/v1")
namespace OrgLang;

model Created<T> {
  @statusCode statusCode: 201;
  @body body: T;
}
model CreatedNoBody {
  @statusCode statusCode: 201;
}
model Ok<T> {
  @statusCode statusCode: 200;
  @body body: T;
}
model OkNoBody {
  @statusCode statusCode: 200;
}
model NoContent {
  @statusCode statusCode: 204;
}

model DiagnosticEvent {
  name: string;
  time: utcDateTime;
  attributes?: Record<string>;
}

model DiagnosticSpan {
  name: string;
  startedAt: utcDateTime;
  duration: int64;
  attributes?: Record<string>;
  events?: DiagnosticEvent[];
  error?: string;
  parentIndex?: int32;
}

/** RFC 9457 Problem Details with an optional request-scoped diagnostic trace. */
model ProblemDetails {
  type?: string;
  title: string;
  status: int32;
  detail?: string;
  instance?: string;
  diagnostics?: DiagnosticSpan[];
}

model ProblemDetailsResponse {
  @statusCode statusCode:
    | 400
    | 401
    | 403
    | 404
    | 405
    | 406
    | 408
    | 409
    | 413
    | 415
    | 422
    | 429
    | 500
    | 501
    | 502
    | 503;
  @header contentType: "application/problem+json";
  @body body: ProblemDetails;
}

// Descriptions
/** Submit description source text for parsing and registration. */
@post
@route("/descriptions")
@extension("x-ogen-operation-group", "Program")
op createDescription(@body source: string): CreatedNoBody;

// Pool Descriptions
/** Create a Pool Description independently from its Type Definition. */
@post
@route("/pools/descriptions")
@extension("x-ogen-operation-group", "Pool")
op createPoolDescription(
  @body request: Pool.CreateDescriptionRequest,
): Created<Pool.CreateDescriptionResponse>;
/** Atomically edit a Pool Description aggregate using its expected revision. */
@patch
@route("/pools/descriptions")
@extension("x-ogen-operation-group", "Pool")
op editPoolDescription(
  @query ns: Any.Uniqsym,
  @query rn: Any.Revnum,
  @body request: Pool.EditDescriptionRequest,
): Ok<Pool.EditDescriptionResponse>;
/** Add a Type Declaration to an existing Pool Description using its expected revision. */
@post
@route("/pools/descriptions/{descId}/type-declarations")
@extension("x-ogen-operation-group", "Pool")
op createPoolTypeDeclaration(
  @path descId: Any.Identity,
  @query rn: Any.Revnum,
  @body request: Pool.CreateTypeDeclarationRequest,
): Created<Pool.CreateTypeDeclarationResponse>;
@patch
@route("/pools/types/{id}")
@extension("x-ogen-operation-group", "Pool")
op modifyPoolTypeDefinition(
  @path id: Any.Identity,
  @query rn: Any.Revnum,
  @body request: Pool.Type.ModifyTypeDefinitionRequest,
): Ok<Pool.Type.DefSnap>;

/** Get a Pool Type Declaration and its signature by logical Type identity. */
@get
@route("/pools/types/{id}/declaration")
@extension("x-ogen-operation-group", "Pool")
op getPoolTypeDeclaration(@path id: Any.Identity): Ok<Pool.Type.DecSnap>;

/** Add a Type Definition to an existing Pool Description using its expected revision. */
@post
@route("/pools/descriptions/{descId}/type-definitions")
@extension("x-ogen-operation-group", "Pool")
op createPoolTypeDefinition(
  @path descId: Any.Identity,
  @query rn: Any.Revnum,
  @body request: Pool.CreateTypeDefinitionRequest,
): Created<Pool.CreateTypeDefinitionResponse>;
/** Create the initial Definition for a Term in an existing Pool Description. */
@post
@route("/pools/descriptions/{descId}/term-definitions")
@extension("x-ogen-operation-group", "Pool")
op createPoolTermDefinition(
  @path descId: Any.Identity,
  @query rn: Any.Revnum,
  @body request: Pool.CreateTermDefinitionRequest,
): Created<Pool.CreateTermDefinitionResponse>;
/** Add a Term Declaration to an existing Pool Description using its expected revision. */
@post
@route("/pools/descriptions/{descId}/term-declarations")
@extension("x-ogen-operation-group", "Pool")
op createPoolTermDeclaration(
  @path descId: Any.Identity,
  @query rn: Any.Revnum,
  @body request: Pool.CreateTermDeclarationRequest,
): Created<Pool.CreateTermDeclarationResponse>;
/** Get a pool type definition snapshot; omit rn to select the latest revision. */
@get
@route("/pools/types/{id}")
@extension("x-ogen-operation-group", "Pool")
op getPoolTypeDefinition(
  @path id: Any.Identity,
  @query rn?: Any.Revnum,
): Ok<Pool.Type.DefSnap>;

// Process declarations and executions
/** Get a process declaration by identity and revision. */
@get
@route("/processes/declarations/{id}")
@extension("x-ogen-operation-group", "Process")
op getProcessDeclaration(
  @path id: Any.Identity,
  @query rn?: Any.Revnum,
): Ok<Proc.Term.DecSnap>;
/** Get the declaration associated with a process. */
@get
@route("/processes/{id}/declaration")
@extension("x-ogen-operation-group", "Process")
op getProcessAssociatedDeclaration(
  @path id: Any.Identity,
  @query rn?: Any.Revnum,
): Ok<Proc.Term.DecSnap>;
/** List execution identities associated with a process. */
@get
@route("/processes/{id}/executions")
@extension("x-ogen-operation-group", "Process")
op listProcessExecutions(@path id: Any.Identity): Ok<Any.Exec.RootRef[]>;
/** Get a process execution; omit rn to select the latest available revision. */
@get
@route("/processes/executions/{id}")
@extension("x-ogen-operation-group", "Process")
op getProcessExecution(
  @path id: Any.Identity,
  @query rn?: Any.Revnum,
): Ok<Proc.Exec.ExecSnap>;
/** Apply one step to a process execution. */
@post
@route("/processes/executions/{id}/steps")
@extension("x-ogen-operation-group", "Process")
op stepProcessExecution(
  @path id: Any.Identity,
  @body spec: Proc.Exec.StepSpec,
): OkNoBody;

// Process Descriptions
/** Create a Proc Description independently from its Type Definition. */
@post
@route("/procs/descriptions")
@extension("x-ogen-operation-group", "Process")
op createProcDescription(
  @body request: Proc.CreateDescriptionRequest,
): Created<Proc.CreateDescriptionResponse>;
/** Atomically edit a Proc Description aggregate using its expected revision. */
@patch
@route("/processes/descriptions")
@extension("x-ogen-operation-group", "Process")
op editProcDescription(
  @query ns: Any.Uniqsym,
  @query rn: Any.Revnum,
  @body request: Proc.EditDescriptionRequest,
): Ok<Proc.EditDescriptionResponse>;
/** Add a Type Declaration to an existing Proc Description using its expected revision. */
@post
@route("/procs/descriptions/{descId}/type-declarations")
@extension("x-ogen-operation-group", "Process")
op createProcessTypeDeclaration(
  @path descId: Any.Identity,
  @query rn: Any.Revnum,
  @body request: Proc.CreateTypeDeclarationRequest,
): Created<Proc.CreateTypeDeclarationResponse>;
@patch
@route("/processes/types/{id}")
@extension("x-ogen-operation-group", "Process")
op modifyProcessTypeDefinition(
  @path id: Any.Identity,
  @query rn: Any.Revnum,
  @body request: Proc.Type.ModifyTypeDefinitionRequest,
): Ok<Proc.Type.DefSnap>;

/** Get a Proc Type Declaration and its signature by logical Type identity. */
@get
@route("/processes/types/{id}/declaration")
@extension("x-ogen-operation-group", "Process")
op getProcessTypeDeclaration(@path id: Any.Identity): Ok<Proc.Type.DecSnap>;

/** Add a Type Definition to an existing Proc Description using its expected revision. */
@post
@route("/procs/descriptions/{descId}/type-definitions")
@extension("x-ogen-operation-group", "Process")
op createProcessTypeDefinition(
  @path descId: Any.Identity,
  @query rn: Any.Revnum,
  @body request: Proc.CreateTypeDefinitionRequest,
): Created<Proc.CreateTypeDefinitionResponse>;
/** Create the initial Definition for a Term in an existing Proc Description. */
@post
@route("/procs/descriptions/{descId}/term-definitions")
@extension("x-ogen-operation-group", "Process")
op createProcessTermDefinition(
  @path descId: Any.Identity,
  @query rn: Any.Revnum,
  @body request: Proc.CreateTermDefinitionRequest,
): Created<Proc.CreateTermDefinitionResponse>;
/** Add a Term Declaration to an existing Proc Description using its expected revision. */
@post
@route("/procs/descriptions/{descId}/term-declarations")
@extension("x-ogen-operation-group", "Process")
op createProcessTermDeclaration(
  @path descId: Any.Identity,
  @query rn: Any.Revnum,
  @body request: Proc.CreateTermDeclarationRequest,
): Created<Proc.CreateTermDeclarationResponse>;
/** Get a process type definition snapshot; omit rn to select the latest revision. */
@get
@route("/processes/types/{id}")
@extension("x-ogen-operation-group", "Process")
op getProcessTypeDefinition(
  @path id: Any.Identity,
  @query rn?: Any.Revnum,
): Ok<Proc.Type.DefSnap>;
/** Get the current declarative term Definition; rn is reserved and currently ignored. */
@get
@route("/processes/{id}/definition")
@extension("x-ogen-operation-group", "Process")
op getProcessDefinition(
  @path id: Any.Identity,
  @query rn?: Any.Revnum,
): Ok<Proc.Term.DefSpec>;
/** Extend a process term Definition using the expected Description revision. */
@patch
@route("/processes/{id}/definition")
@extension("x-ogen-operation-group", "Process")
op extendProcessDefinition(
  @path id: Any.Identity,
  @query rn: Any.Revnum,
  @body extension: Proc.Term.DefSpec,
): Ok<Any.Desc.RootPtr>;

// Pool declarations and executions
/** Get the declaration associated with a pool. */
@get
@route("/pools/{id}/declaration")
@extension("x-ogen-operation-group", "Pool")
op getPoolAssociatedDeclaration(
  @path id: Any.Identity,
  @query rn?: Any.Revnum,
): Ok<Pool.Term.DecSnap>;
/** Get the current declarative term Definition; rn is reserved and currently ignored. */
@get
@route("/pools/{id}/definition")
@extension("x-ogen-operation-group", "Pool")
op getPoolDefinition(
  @path id: Any.Identity,
  @query rn?: Any.Revnum,
): Ok<Pool.Term.DefSpec>;
/** Extend a pool term Definition using the expected Description revision. */
@patch
@route("/pools/{id}/definition")
@extension("x-ogen-operation-group", "Pool")
op extendPoolDefinition(
  @path id: Any.Identity,
  @query rn: Any.Revnum,
  @body extension: Pool.Term.DefSpec,
): Ok<Any.Desc.RootPtr>;
/** List execution identities associated with a pool. */
@get
@route("/pools/{id}/executions")
@extension("x-ogen-operation-group", "Pool")
op listPoolExecutions(@path id: Any.Identity): Ok<Any.Exec.RootRef[]>;
/** Create a pool execution and return its identity. */
@post
@route("/pools/executions")
@extension("x-ogen-operation-group", "Pool")
op createPoolExecution(@body spec: Any.EvalSpec): Created<Any.Exec.RootRef>;
/** Apply a batch of steps to pool executions. */
@post
@route("/pools/executions/steps")
@extension("x-ogen-operation-group", "Pool")
op stepPoolExecution(@body spec: Pool.Exec.StepSpec): NoContent;
/** Spawn a child execution from a pool execution and return its identity. */
@post
@route("/pools/executions/spawns")
@extension("x-ogen-operation-group", "Pool")
op spawnPoolExecution(
  @body spec: Pool.Exec.StepSpec,
): Created<Any.Exec.RootRef>;
