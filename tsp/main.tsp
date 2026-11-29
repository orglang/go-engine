import "@typespec/http";
import "@typespec/openapi3";

import "./models/any/type.tsp";
import "./models/any/type/link.tsp";
import "./models/any/term.tsp";
import "./models/any/term/var.tsp";
import "./models/any/exec/root.tsp";
import "./models/any/prog/root.tsp";
import "./models/proc/program.tsp";
import "./models/pool/program.tsp";
import "./models/any/comm/var.tsp";
import "./models/any/eval.tsp";
import "./models/proc/type/expr.tsp";
import "./models/proc/type/def.tsp";
import "./models/proc/term/expr.tsp";
import "./models/proc/term/def.tsp";
import "./models/proc/term/dec.tsp";
import "./models/proc/exec.tsp";
import "./models/pool/type/expr.tsp";
import "./models/pool/type/def.tsp";
import "./models/pool/term/expr.tsp";
import "./models/pool/term/def.tsp";
import "./models/pool/term/dec.tsp";
import "./models/pool/exec.tsp";

using TypeSpec.Http;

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

// Programs

/** Submit program source text for parsing and registration. */
@post
@route("/programs")
op createProgram(@body source: string): CreatedNoBody;

// Pool Programs

/** Create a Pool Program independently from its Type Definition. */
@post
@route("/pools/programs")
op createPoolProgram(
  @body request: Pool.CreateProgramRequest,
): Created<Pool.CreateProgramResponse>;

/** Add a Type Definition to an existing Pool Program using its expected revision. */
@post
@route("/pools/programs/{progId}/type-definitions")
op createPoolTypeDefinition(
  @path progId: string,
  @query rn: int64,
  @body request: Pool.CreateTypeDefinitionRequest,
): Created<Pool.CreateTypeDefinitionResponse>;

/** Add a Term Declaration to an existing Pool Program using its expected revision. */
@post
@route("/pools/programs/{progId}/term-declarations")
op createPoolTermDeclaration(
  @path progId: string,
  @query rn: int64,
  @body request: Pool.CreateTermDeclarationRequest,
): Created<Pool.CreateTermDeclarationResponse>;

/** Get a pool type definition snapshot; omit rn to select the latest revision. */
@get
@route("/pools/types/{id}")
op getPoolTypeDefinition(
  @path id: string,
  @query rn?: int64,
): Ok<Pool.Type.DefSnap>;

// Process declarations and executions

/** Create a process declaration and return its identity. */
@post
@route("/processes/declarations")
op createProcessDeclaration(@body spec: Proc.DecSpec): Created<Any.TermRef>;

/** Get a process declaration by identity and revision. */
@get
@route("/processes/declarations/{id}")
op getProcessDeclaration(@path id: string, @query rn?: int64): Ok<Proc.DecSnap>;

/** Get the declaration associated with a process. */
@get
@route("/processes/{id}/declaration")
op getProcessAssociatedDeclaration(
  @path id: string,
  @query rn?: int64,
): Ok<Proc.DecSnap>;

/** List execution identities associated with a process. */
@get
@route("/processes/{id}/executions")
op listProcessExecutions(@path id: string): Ok<Any.Exec.RootRef[]>;

/** Get a process execution; omit rn to select the latest available revision. */
@get
@route("/processes/executions/{id}")
op getProcessExecution(@path id: string, @query rn?: int64): Ok<Proc.ExecSnap>;

/** Apply one step to a process execution. */
@post
@route("/processes/executions/{id}/steps")
op stepProcessExecution(@path id: string, @body spec: Proc.StepSpec): OkNoBody;

// Process Programs

/** Create a Proc Program independently from its Type Definition. */
@post
@route("/procs/programs")
op createProcProgram(
  @body request: Proc.CreateProgramRequest,
): Created<Proc.CreateProgramResponse>;

/** Add a Type Definition to an existing Proc Program using its expected revision. */
@post
@route("/procs/programs/{progId}/type-definitions")
op createProcessTypeDefinition(
  @path progId: string,
  @query rn: int64,
  @body request: Proc.CreateTypeDefinitionRequest,
): Created<Proc.CreateTypeDefinitionResponse>;

/** Add a Term Declaration to an existing Proc Program using its expected revision. */
@post
@route("/procs/programs/{progId}/term-declarations")
op createProcessTermDeclaration(
  @path progId: string,
  @query rn: int64,
  @body request: Proc.CreateTermDeclarationRequest,
): Created<Proc.CreateTermDeclarationResponse>;

/** Get a process type definition snapshot; omit rn to select the latest revision. */
@get
@route("/processes/types/{id}")
op getProcessTypeDefinition(
  @path id: string,
  @query rn?: int64,
): Ok<Proc.Type.DefSnap>;

/** Get the current declarative term Definition; rn is reserved and currently ignored. */
@get
@route("/processes/{id}/definition")
op getProcessDefinition(
  @path id: string,
  @query rn?: int64,
): Ok<Proc.Term.DefinitionSpec>;

/** Extend a process term Definition using the expected Description revision. */
@patch
@route("/processes/{id}/definition")
op extendProcessDefinition(
  @path id: string,
  @query rn: int64,
  @body extension: Proc.Term.DefinitionSpec,
): Ok<Any.TermRef>;

// Pool declarations and executions

/** Create a pool declaration and return its identity. */
@post
@route("/pools/declarations")
op createPoolDeclaration(@body spec: Pool.DecSpec): Created<Any.TermRef>;

/** Get the declaration associated with a pool. */
@get
@route("/pools/{id}/declaration")
op getPoolAssociatedDeclaration(
  @path id: string,
  @query rn?: int64,
): Ok<Pool.DecSnap>;

/** Get the current declarative term Definition; rn is reserved and currently ignored. */
@get
@route("/pools/{id}/definition")
op getPoolDefinition(
  @path id: string,
  @query rn?: int64,
): Ok<Pool.Term.DefinitionSpec>;

/** Extend a pool term Definition using the expected Description revision. */
@patch
@route("/pools/{id}/definition")
op extendPoolDefinition(
  @path id: string,
  @query rn: int64,
  @body extension: Pool.Term.DefinitionSpec,
): Ok<Any.TermRef>;

/** List execution identities associated with a pool. */
@get
@route("/pools/{id}/executions")
op listPoolExecutions(@path id: string): Ok<Any.Exec.RootRef[]>;

/** Create a pool execution and return its identity. */
@post
@route("/pools/executions")
op createPoolExecution(@body spec: Any.EvalSpec): Created<Any.Exec.RootRef>;

/** Apply a batch of steps to pool executions. */
@post
@route("/pools/executions/steps")
op stepPoolExecution(@body spec: Pool.StepSpec): NoContent;

/** Spawn a child execution from a pool execution and return its identity. */
@post
@route("/pools/executions/spawns")
op spawnPoolExecution(@body spec: Pool.StepSpec): Created<Any.Exec.RootRef>;
