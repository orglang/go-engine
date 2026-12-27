import "@typespec/http";
import "@typespec/openapi3";
import "@typespec/openapi";

import "./models/any/scalars.tsp";
import "./models/any/pattern/expr.tsp";
import "./models/any/data/expr.tsp";
import "./models/any/term/var.tsp";
import "./models/any/type/var.tsp";
import "./models/any/exec/root.tsp";
import "./models/any/desc/root.tsp";
import "./models/agcy/exec/root.tsp";
import "./models/team/exec/root.tsp";
import "./models/any/imp/var.tsp";
import "./models/proc/desc/root.tsp";
import "./models/pool/desc/root.tsp";
import "./models/any/comm/var.tsp";
import "./models/any/eval.tsp";
import "./models/operations.tsp";
import "./models/proc/desc/type/expr.tsp";
import "./models/proc/type/decl.tsp";
import "./models/proc/type.tsp";
import "./models/proc/type/def.tsp";
import "./models/proc/term.tsp";
import "./models/proc/desc/term/expr.tsp";
import "./models/proc/exec/term/expr.tsp";

import "./models/proc/term/decl.tsp";
import "./models/proc/exec/root.tsp";
import "./models/proc/exec/step.tsp";
import "./models/proc/exec/drive.tsp";
import "./models/pool/desc/type/expr.tsp";
import "./models/pool/type/decl.tsp";
import "./models/pool/type.tsp";
import "./models/pool/type/def.tsp";
import "./models/pool/term.tsp";
import "./models/pool/desc/term/expr.tsp";
import "./models/pool/exec/term/expr.tsp";

import "./models/pool/term/decl.tsp";
import "./models/pool/exec/root.tsp";
import "./models/pool/exec/step.tsp";
import "./models/pool/exec/drive.tsp";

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

model ProblemDetailsResp {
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

// AgcyRoot identities and authentication
/** Create an AgcyRoot. The server generates its identity and initial revision. */
@put
@route("/agencies")
@extension("x-ogen-operation-group", "Agency")
op createAgency(@body request: AgcyEditReq): Created<AgcyEditResp>;

/** Add or update credentials on an AgcyRoot using its expected revision. */
@put
@route("/agencies/{id}")
@extension("x-ogen-operation-group", "Agency")
op editAgency(
  @path id: Any.Identity,
  @query rn: Any.Revnum,
  @body request: AgcyEditReq,
): Ok<AgcyEditResp>;

/** Retrieve an AgcyRoot and public credential metadata. */
@get
@route("/agencies/{id}")
@extension("x-ogen-operation-group", "Agency")
op retrieveAgency(@path id: Any.Identity): Ok<AgcyRetrieveResp>;

/** Verify a credential and create an indefinite Session. The bearer token is returned once. */
@post
@route("/agencies/{id}/sessions")
@extension("x-ogen-operation-group", "Agency")
op authenticateAgency(
  @path id: Any.Identity,
  @query rn: Any.Revnum,
  @body request: AgcyAuthReq,
): Created<AgcyAuthResp>;

// TeamRoot identity and Position responsibility
/** Create a TeamRoot. The server generates its identity and initial revision. */
@put
@route("/teams")
@extension("x-ogen-operation-group", "Team")
op createTeam(@body request: CreateTeamReq): Created<CreateTeamResp>;

/** Apply partial TeamRoot and Position changes using the expected revision. */
@put
@route("/teams/")
@extension("x-ogen-operation-group", "Team")
op editTeam(
  @query qn: Any.Uniqsym,
  @query rn: Any.Revnum,
  @body request: EditTeamReq,
): Ok<EditTeamResp>;

/** Retrieve the current TeamRoot and all its Positions. */
@get
@route("/teams/")
@extension("x-ogen-operation-group", "Team")
op retrieveTeam(
  @query qn: Any.Uniqsym,
  @query rn: Any.Revnum,
): Ok<RetrieveTeamResp>;

/** Add responsibility links for a Position under its TeamRoot revision. */
@put
@route("/teams/{exec_id}/positions/{posn_id}/duty")
@extension("x-ogen-operation-group", "Team")
op editTeamDuty(
  @path exec_id: Any.Identity,
  @path posn_id: Any.Identity,
  @query rn: Any.Revnum,
  @body request: EditDutyReq,
): Ok<EditDutyResp>;

// Pool Descriptions
/** Atomically edit a Pool Description aggregate using its expected revision. */
@patch
@route("/pools/descriptions")
@extension("x-ogen-operation-group", "Pool")
op editPoolDescription(
  @query ns: Any.Uniqsym,
  @query rn?: Any.Revnum,
  @body request: EditPoolDescReq,
): Ok<EditPoolDescResp>;
/** Add a Type Declaration to an existing Pool Description using its expected revision. */
@post
@route("/pools/descriptions/{descId}/type-declarations")
@extension("x-ogen-operation-group", "Pool")
op createPoolTypeDeclaration(
  @path descId: Any.Identity,
  @query rn: Any.Revnum,
  @body request: CreatePoolTypeDeclReq,
): Created<CreatePoolTypeDeclResp>;
@patch
@route("/pools/types/{id}")
@extension("x-ogen-operation-group", "Pool")
op modifyPoolTypeDefinition(
  @path id: Any.Identity,
  @query rn: Any.Revnum,
  @body request: ModifyPoolTypeDefReq,
): Ok<ModifyPoolTypeDefResp>;

/** Get a Pool Type Declaration and its signature by logical Type identity. */
@get
@route("/pools/types/{id}/declaration")
@extension("x-ogen-operation-group", "Pool")
op getPoolTypeDeclaration(@path id: Any.Identity): Ok<Pool.Type.DeclSnap>;

/** Add a Type Definition to an existing Pool Description using its expected revision. */
@post
@route("/pools/descriptions/{descId}/type-definitions")
@extension("x-ogen-operation-group", "Pool")
op createPoolTypeDefinition(
  @path descId: Any.Identity,
  @query rn: Any.Revnum,
  @body request: CreatePoolTypeDefReq,
): Created<CreatePoolTypeDefResp>;
/** Create the initial Definition for a Term in an existing Pool Description. */
@post
@route("/pools/descriptions/{descId}/term-definitions")
@extension("x-ogen-operation-group", "Pool")
op createPoolTermDefinition(
  @path descId: Any.Identity,
  @query rn: Any.Revnum,
  @body request: CreatePoolTermDefReq,
): Created<CreatePoolTermDefResp>;
/** Add a Term Declaration to an existing Pool Description using its expected revision. */
@post
@route("/pools/descriptions/{descId}/term-declarations")
@extension("x-ogen-operation-group", "Pool")
op createPoolTermDeclaration(
  @path descId: Any.Identity,
  @query rn: Any.Revnum,
  @body request: CreatePoolTermDeclReq,
): Created<CreatePoolTermDeclResp>;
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
): Ok<Proc.Term.DeclSnap>;
/** Get the declaration associated with a process. */
@get
@route("/processes/{id}/declaration")
@extension("x-ogen-operation-group", "Process")
op getProcessAssociatedDeclaration(
  @path id: Any.Identity,
  @query rn?: Any.Revnum,
): Ok<Proc.Term.DeclSnap>;
/** List execution identities associated with a process. */
@get
@route("/processes/{id}/executions")
@extension("x-ogen-operation-group", "Process")
op listProcessExecutions(@path id: Any.Identity): Ok<Any.Exec.RootPtr[]>;
/** Get a process execution; omit rn to select the latest available revision. */
@get
@route("/processes/executions/{id}")
@extension("x-ogen-operation-group", "Process")
op getProcessExecution(
  @path id: Any.Identity,
  @query rn?: Any.Revnum,
): Ok<Proc.Exec.ExecSnap>;
/** Create an Execution; the adapter invokes DriveExec with a zero RootPtr. */
@post
@route("/processes/executions")
@extension("x-ogen-operation-group", "Process")
op createProcessExecution(
  @body request: Proc.Exec.DriveExecReq,
): Ok<Proc.Exec.DriveExecRes>;
/** Drive an existing Execution; the adapter builds RootPtr from id and expected rn. */
@post
@route("/processes/executions/{id}")
@extension("x-ogen-operation-group", "Process")
op driveProcessExecution(
  @path id: Any.Identity,
  @query rn: Any.Revnum,
  @body request: Proc.Exec.DriveExecReq,
): Ok<Proc.Exec.DriveExecRes>;

/** Apply one legacy step to a process execution. */
@post
@route("/processes/executions/{id}/steps")
@extension("x-ogen-operation-group", "Process")
op stepProcessExecution(
  @path id: Any.Identity,
  @body spec: Proc.Exec.OldStepSpec,
): OkNoBody;

// Process Descriptions
/** Atomically edit a Proc Description aggregate using its expected revision. */
@patch
@route("/processes/descriptions")
@extension("x-ogen-operation-group", "Process")
op editProcDescription(
  @query ns: Any.Uniqsym,
  @query rn?: Any.Revnum,
  @body request: EditProcDescReq,
): Ok<EditProcDescResp>;
/** Add a Type Declaration to an existing Proc Description using its expected revision. */
@post
@route("/procs/descriptions/{descId}/type-declarations")
@extension("x-ogen-operation-group", "Process")
op createProcessTypeDeclaration(
  @path descId: Any.Identity,
  @query rn: Any.Revnum,
  @body request: CreateProcTypeDeclReq,
): Created<CreateProcTypeDeclResp>;
@patch
@route("/processes/types/{id}")
@extension("x-ogen-operation-group", "Process")
op modifyProcessTypeDefinition(
  @path id: Any.Identity,
  @query rn: Any.Revnum,
  @body request: ModifyProcTypeDefReq,
): Ok<ModifyProcTypeDefResp>;

/** Get a Proc Type Declaration and its signature by logical Type identity. */
@get
@route("/processes/types/{id}/declaration")
@extension("x-ogen-operation-group", "Process")
op getProcessTypeDeclaration(@path id: Any.Identity): Ok<Proc.Type.DeclSnap>;

/** Add a Type Definition to an existing Proc Description using its expected revision. */
@post
@route("/procs/descriptions/{descId}/type-definitions")
@extension("x-ogen-operation-group", "Process")
op createProcessTypeDefinition(
  @path descId: Any.Identity,
  @query rn: Any.Revnum,
  @body request: CreateProcTypeDefReq,
): Created<CreateProcTypeDefResp>;
/** Create the initial Definition for a Term in an existing Proc Description. */
@post
@route("/procs/descriptions/{descId}/term-definitions")
@extension("x-ogen-operation-group", "Process")
op createProcessTermDefinition(
  @path descId: Any.Identity,
  @query rn: Any.Revnum,
  @body request: CreateProcTermDefReq,
): Created<CreateProcTermDefResp>;
/** Add a Term Declaration to an existing Proc Description using its expected revision. */
@post
@route("/procs/descriptions/{descId}/term-declarations")
@extension("x-ogen-operation-group", "Process")
op createProcessTermDeclaration(
  @path descId: Any.Identity,
  @query rn: Any.Revnum,
  @body request: CreateProcTermDeclReq,
): Created<CreateProcTermDeclResp>;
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
): Ok<Proc.Desc.Term.ExprSpec>;
/** Extend a process term Definition using the expected Description revision. */
@patch
@route("/processes/{id}/definition")
@extension("x-ogen-operation-group", "Process")
op extendProcessDefinition(
  @path id: Any.Identity,
  @query rn: Any.Revnum,
  @body extension: Proc.Desc.Term.ExprSpec,
): Ok<Any.Desc.RootPtr>;

// Pool declarations and executions
/** Get the declaration associated with a pool. */
@get
@route("/pools/{id}/declaration")
@extension("x-ogen-operation-group", "Pool")
op getPoolAssociatedDeclaration(
  @path id: Any.Identity,
  @query rn?: Any.Revnum,
): Ok<Pool.Term.DeclSnap>;
/** Get the current declarative term Definition; rn is reserved and currently ignored. */
@get
@route("/pools/{id}/definition")
@extension("x-ogen-operation-group", "Pool")
op getPoolDefinition(
  @path id: Any.Identity,
  @query rn?: Any.Revnum,
): Ok<Pool.Desc.Term.ExprSpec>;
/** Extend a pool term Definition using the expected Description revision. */
@patch
@route("/pools/{id}/definition")
@extension("x-ogen-operation-group", "Pool")
op extendPoolDefinition(
  @path id: Any.Identity,
  @query rn: Any.Revnum,
  @body extension: Pool.Desc.Term.ExprSpec,
): Ok<Any.Desc.RootPtr>;
/** List execution identities associated with a pool. */
@get
@route("/pools/{id}/executions")
@extension("x-ogen-operation-group", "Pool")
op listPoolExecutions(@path id: Any.Identity): Ok<Any.Exec.EvalPtr[]>;
/** Create one Evaluation using the legacy single-Evaluation contract. */
@post
@route("/pools/evaluations")
@extension("x-ogen-operation-group", "Pool")
op createPoolEvaluation(@body spec: Any.EvalSpec): Created<Any.Exec.EvalPtr>;
/** Create an Execution and apply its initial aggregate mutation. */
@post
@route("/pools/executions")
@extension("x-ogen-operation-group", "Pool")
op createPoolExecution(
  @body request: Pool.Exec.DriveExecReq,
): Ok<Pool.Exec.DriveExecRes>;
/** Apply an aggregate mutation using the expected Execution revision. */
@post
@route("/pools/executions/{id}")
@extension("x-ogen-operation-group", "Pool")
op drivePoolExecution(
  @path id: Any.Identity,
  @query rn: Any.Revnum,
  @body request: Pool.Exec.DriveExecReq,
): Ok<Pool.Exec.DriveExecRes>;
/** Apply a batch of steps to pool executions. */
@post
@route("/pools/executions/steps")
@extension("x-ogen-operation-group", "Pool")
op stepPoolExecution(@body spec: Pool.Exec.OldStepSpec): NoContent;
/** Spawn a child execution from a pool execution and return its identity. */
@post
@route("/pools/executions/spawns")
@extension("x-ogen-operation-group", "Pool")
op spawnPoolExecution(
  @body spec: Pool.Exec.OldStepSpec,
): Created<Any.Exec.EvalPtr>;
