import "./any/desc/root.tsp";
import "./agcy/exec/root.tsp";
import "./team/exec/root.tsp";
import "./any/scalars.tsp";
import "./any/term/var.tsp";
import "./proc/type/decl.tsp";
import "./proc/type/def.tsp";
import "./proc/term/decl.tsp";
import "./proc/desc/root.tsp";
import "./proc/desc/term/expr.tsp";
import "./proc/desc/type/expr.tsp";
import "./pool/type/decl.tsp";
import "./pool/type/def.tsp";
import "./pool/term/decl.tsp";
import "./pool/desc/root.tsp";
import "./pool/desc/term/expr.tsp";
import "./pool/desc/type/expr.tsp";

namespace OrgLang;

// Process Description operations
model CreateProcTypeDeclReq {
  type_decl: Proc.Type.SigSpec;
}
model CreateProcTypeDeclResp {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
model CreateProcTypeDefReq {
  type_def: Proc.Type.DefSpec;
}
model CreateProcTypeDefResp {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
model CreateProcTermDeclReq {
  term_name: Any.Symbol;
  liab_var: Any.Term.VarSpec;
  asset_vars: Any.Term.VarSpec[];
}
model CreateProcTermDeclResp {
  term_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
model CreateProcTermDefReq {
  term_name: Any.Symbol;
  term_expr: Proc.Desc.Term.ExprSpec;
}
model CreateProcTermDefResp {
  term_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
model EditProcDescReq {
  desc_decl?: Any.Desc.DeclSpec;
  desc_def?: Proc.Desc.DefSpec;
}
model EditProcDescResp {
  desc_ptr: Any.Desc.RootPtr;
}
model ModifyProcTypeDefReq {
  type_expr: Proc.Desc.Type.ExprSpec;
}
model ModifyProcTypeDefResp {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
  type_def: Proc.Type.DefSpec;
}

// Pool Description operations
model CreatePoolTypeDeclReq {
  type_decl: Pool.Type.SigSpec;
}
model CreatePoolTypeDeclResp {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
model CreatePoolTypeDefReq {
  type_def: Pool.Type.DefSpec;
}
model CreatePoolTypeDefResp {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
model CreatePoolTermDeclReq {
  term_name: Any.Symbol;
  liab_var: Any.Term.VarSpec;
  asset_vars: Any.Term.VarSpec[];
}
model CreatePoolTermDeclResp {
  term_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
model CreatePoolTermDefReq {
  term_name: Any.Symbol;
  term_expr: Pool.Desc.Term.ExprSpec;
}
model CreatePoolTermDefResp {
  term_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
model EditPoolDescReq {
  desc_decl?: Any.Desc.DeclSpec;
  desc_def?: Pool.Desc.DefSpec;
}
model EditPoolDescResp {
  desc_ptr: Any.Desc.RootPtr;
}
model ModifyPoolTypeDefReq {
  type_expr: Pool.Desc.Type.ExprSpec;
}
model ModifyPoolTypeDefResp {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
  type_expr: Pool.Desc.Type.ExprSpec;
}

// AgcyRoot identity and authentication operations
model AgcyEditReq {
  spec: Agcy.Exec.AgcySpec;
}
model AgcyEditResp {
  agcy_ptr: Any.Exec.RootPtr;
}
model AgcyRetrieveReq {
  agcy_id: Any.Identity;
}
model AgcyRetrieveResp {
  agcy_rec: Agcy.Exec.AgcyRec;
}
model AgcyAuthReq {
  sess_spec: Agcy.Exec.SessSpec;
}
model AgcyAuthResp {
  /** Opaque bearer token; returned once and never persisted. */
  sess_tkn: string;
}


// TeamRoot, Position, and responsibility operations
model CreateTeamReq {
  spec: Team.Exec.TeamSpec;
}
model CreateTeamResp {
  team_rec: Team.Exec.TeamRec;
}
model EditTeamReq {
  spec: Team.Exec.TeamSpec;
}
model EditTeamResp {
  team_rec: Team.Exec.TeamRec;
}
model RetrieveTeamReq {
  exec_qn: Any.Uniqsym;
  exec_rn: Any.Revnum;
}
model RetrieveTeamResp {
  team_rec: Team.Exec.TeamRec;
}
model EditDutyReq {
  spec: Team.Exec.DutySpec;
}
model EditDutyResp {
  duty_rec: Team.Exec.DutyRec;
}
