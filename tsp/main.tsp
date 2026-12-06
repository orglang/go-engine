import "@typespec/http";
import "@typespec/openapi3";

import "./models/any/identifiers.tsp";
import "./models/any/term/var.tsp";
import "./models/any/type/link.tsp";
import "./models/any/type/var.tsp";
import "./models/any/exec/root.tsp";
import "./models/any/desc/root.tsp";
import "./models/proc/description.tsp";
import "./models/pool/description.tsp";
import "./models/any/comm/var.tsp";
import "./models/any/eval.tsp";
import "./models/proc/type/expr.tsp";
import "./models/proc/type/dec.tsp";
import "./models/proc/type/def.tsp";
import "./models/proc/term/expr.tsp";
import "./models/proc/term/def.tsp";
import "./models/proc/term/dec.tsp";
import "./models/proc/exec.tsp";
import "./models/pool/type/expr.tsp";
import "./models/pool/type/dec.tsp";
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

// Descriptions
/** Submit description source text for parsing and registration. */
@post
@route("/descriptions")
op createDescription(@body source: string): CreatedNoBody;

// Pool Descriptions
/** Create a Pool Description independently from its Type Definition. */
@post
@route("/pools/descriptions")
op createPoolDescription(
  @body request: Pool.CreateDescriptionRequest,
): Created<Pool.CreateDescriptionResponse>;
/** Add a Type Declaration to an existing Pool Description using its expected revision. */
@post
@route("/pools/descriptions/{descId}/type-declarations")
op createPoolTypeDeclaration(
  @path descId: Any.Identity,
  @query rn: Any.Seqnum,
  @body request: Pool.CreateTypeDeclarationRequest,
): Created<Pool.CreateTypeDeclarationResponse>;
@patch
@route("/pools/types/{id}")
op modifyPoolTypeDefinition(
  @path id: Any.Identity,
  @query rn: Any.Seqnum,
  @body request: Pool.Type.ModifyTypeDefinitionRequest,
): Ok<Pool.Type.DefSnap>;

/** Get a Pool Type Declaration and its signature by logical Type identity. */
@get
@route("/pools/types/{id}/declaration")
op getPoolTypeDeclaration(@path id: Any.Identity): Ok<Pool.Type.DecSnap>;

/** Add a Type Definition to an existing Pool Description using its expected revision. */
@post
@route("/pools/descriptions/{descId}/type-definitions")
op createPoolTypeDefinition(
  @path descId: Any.Identity,
  @query rn: Any.Seqnum,
  @body request: Pool.CreateTypeDefinitionRequest,
): Created<Pool.CreateTypeDefinitionResponse>;
/** Create the initial Definition for a Term in an existing Pool Description. */
@post
@route("/pools/descriptions/{descId}/term-definitions")
op createPoolTermDefinition(
  @path descId: Any.Identity,
  @query rn: Any.Seqnum,
  @body request: Pool.CreateTermDefinitionRequest,
): Created<Pool.CreateTermDefinitionResponse>;
/** Add a Term Declaration to an existing Pool Description using its expected revision. */
@post
@route("/pools/descriptions/{descId}/term-declarations")
op createPoolTermDeclaration(
  @path descId: Any.Identity,
  @query rn: Any.Seqnum,
  @body request: Pool.CreateTermDeclarationRequest,
): Created<Pool.CreateTermDeclarationResponse>;
/** Get a pool type definition snapshot; omit rn to select the latest revision. */
@get
@route("/pools/types/{id}")
op getPoolTypeDefinition(
  @path id: Any.Identity,
  @query rn?: Any.Seqnum,
): Ok<Pool.Type.DefSnap>;

// Process declarations and executions
/** Get a process declaration by identity and revision. */
@get
@route("/processes/declarations/{id}")
op getProcessDeclaration(
  @path id: Any.Identity,
  @query rn?: Any.Seqnum,
): Ok<Proc.DecSnap>;
/** Get the declaration associated with a process. */
@get
@route("/processes/{id}/declaration")
op getProcessAssociatedDeclaration(
  @path id: Any.Identity,
  @query rn?: Any.Seqnum,
): Ok<Proc.DecSnap>;
/** List execution identities associated with a process. */
@get
@route("/processes/{id}/executions")
op listProcessExecutions(@path id: Any.Identity): Ok<Any.Exec.RootRef[]>;
/** Get a process execution; omit rn to select the latest available revision. */
@get
@route("/processes/executions/{id}")
op getProcessExecution(
  @path id: Any.Identity,
  @query rn?: Any.Seqnum,
): Ok<Proc.ExecSnap>;
/** Apply one step to a process execution. */
@post
@route("/processes/executions/{id}/steps")
op stepProcessExecution(
  @path id: Any.Identity,
  @body spec: Proc.StepSpec,
): OkNoBody;

// Process Descriptions
/** Create a Proc Description independently from its Type Definition. */
@post
@route("/procs/descriptions")
op createProcDescription(
  @body request: Proc.CreateDescriptionRequest,
): Created<Proc.CreateDescriptionResponse>;
/** Add a Type Declaration to an existing Proc Description using its expected revision. */
@post
@route("/procs/descriptions/{descId}/type-declarations")
op createProcessTypeDeclaration(
  @path descId: Any.Identity,
  @query rn: Any.Seqnum,
  @body request: Proc.CreateTypeDeclarationRequest,
): Created<Proc.CreateTypeDeclarationResponse>;
@patch
@route("/processes/types/{id}")
op modifyProcessTypeDefinition(
  @path id: Any.Identity,
  @query rn: Any.Seqnum,
  @body request: Proc.Type.ModifyTypeDefinitionRequest,
): Ok<Proc.Type.DefSnap>;

/** Get a Proc Type Declaration and its signature by logical Type identity. */
@get
@route("/processes/types/{id}/declaration")
op getProcessTypeDeclaration(@path id: Any.Identity): Ok<Proc.Type.DecSnap>;

/** Add a Type Definition to an existing Proc Description using its expected revision. */
@post
@route("/procs/descriptions/{descId}/type-definitions")
op createProcessTypeDefinition(
  @path descId: Any.Identity,
  @query rn: Any.Seqnum,
  @body request: Proc.CreateTypeDefinitionRequest,
): Created<Proc.CreateTypeDefinitionResponse>;
/** Create the initial Definition for a Term in an existing Proc Description. */
@post
@route("/procs/descriptions/{descId}/term-definitions")
op createProcessTermDefinition(
  @path descId: Any.Identity,
  @query rn: Any.Seqnum,
  @body request: Proc.CreateTermDefinitionRequest,
): Created<Proc.CreateTermDefinitionResponse>;
/** Add a Term Declaration to an existing Proc Description using its expected revision. */
@post
@route("/procs/descriptions/{descId}/term-declarations")
op createProcessTermDeclaration(
  @path descId: Any.Identity,
  @query rn: Any.Seqnum,
  @body request: Proc.CreateTermDeclarationRequest,
): Created<Proc.CreateTermDeclarationResponse>;
/** Get a process type definition snapshot; omit rn to select the latest revision. */
@get
@route("/processes/types/{id}")
op getProcessTypeDefinition(
  @path id: Any.Identity,
  @query rn?: Any.Seqnum,
): Ok<Proc.Type.DefSnap>;
/** Get the current declarative term Definition; rn is reserved and currently ignored. */
@get
@route("/processes/{id}/definition")
op getProcessDefinition(
  @path id: Any.Identity,
  @query rn?: Any.Seqnum,
): Ok<Proc.Term.DefinitionSpec>;
/** Extend a process term Definition using the expected Description revision. */
@patch
@route("/processes/{id}/definition")
op extendProcessDefinition(
  @path id: Any.Identity,
  @query rn: Any.Seqnum,
  @body extension: Proc.Term.DefinitionSpec,
): Ok<Any.Desc.RootRef>;

// Pool declarations and executions
/** Get the declaration associated with a pool. */
@get
@route("/pools/{id}/declaration")
op getPoolAssociatedDeclaration(
  @path id: Any.Identity,
  @query rn?: Any.Seqnum,
): Ok<Pool.DecSnap>;
/** Get the current declarative term Definition; rn is reserved and currently ignored. */
@get
@route("/pools/{id}/definition")
op getPoolDefinition(
  @path id: Any.Identity,
  @query rn?: Any.Seqnum,
): Ok<Pool.Term.DefinitionSpec>;
/** Extend a pool term Definition using the expected Description revision. */
@patch
@route("/pools/{id}/definition")
op extendPoolDefinition(
  @path id: Any.Identity,
  @query rn: Any.Seqnum,
  @body extension: Pool.Term.DefinitionSpec,
): Ok<Any.Desc.RootRef>;
/** List execution identities associated with a pool. */
@get
@route("/pools/{id}/executions")
op listPoolExecutions(@path id: Any.Identity): Ok<Any.Exec.RootRef[]>;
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
