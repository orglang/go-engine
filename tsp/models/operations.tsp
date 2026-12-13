import "./any/desc/root.tsp";
import "./any/identifiers.tsp";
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
  spec: Proc.Type.SigSpec;
}
model CreateProcTypeDeclResp {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
model CreateProcTypeDefReq {
  spec: Proc.Type.DefSpec;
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
  spec: Proc.Desc.Term.ExprSpec;
}
model CreateProcTermDefResp {
  term_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
model EditProcDescReq {
  decl?: Any.Desc.DeclSpec;
  def?: Proc.Desc.DefSpec;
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
  spec: Proc.Type.DefSpec;
}

// Pool Description operations
model CreatePoolTypeDeclReq {
  spec: Pool.Type.SigSpec;
}
model CreatePoolTypeDeclResp {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
model CreatePoolTypeDefReq {
  spec: Pool.Type.DefSpec;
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
  spec: Pool.Desc.Term.ExprSpec;
}
model CreatePoolTermDefResp {
  term_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
model EditPoolDescReq {
  decl?: Any.Desc.DeclSpec;
  def?: Pool.Desc.DefSpec;
}
model EditPoolDescResp {
  desc_ptr: Any.Desc.RootPtr;
}
model ModifyPoolTypeDefReq {
  expr: Pool.Desc.Type.ExprSpec;
}
model ModifyPoolTypeDefResp {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
  expr: Pool.Desc.Type.ExprSpec;
}
