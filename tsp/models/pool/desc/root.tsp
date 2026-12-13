import "../../any/desc/root.tsp";
import "../../any/identifiers.tsp";
import "../../any/term/var.tsp";
import "../type/def.tsp";
import "../type/decl.tsp";
import "../type.tsp";
import "./term/expr.tsp";
import "../term/decl.tsp";

namespace OrgLang.Pool;

model CreateTypeDeclReq {
  spec: Type.SigSpec;
}
model CreateTypeDeclResp {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
model CreateTypeDefReq {
  spec: Type.DefSpec;
}
model CreateTypeDefResp {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
model CreateTermDeclReq {
  term_name: Any.Symbol;
  liab_var: Any.Term.VarSpec;
  asset_vars: Any.Term.VarSpec[];
}
model CreateTermDeclResp {
  term_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
model CreateTermDefReq {
  term_name: Any.Symbol;
  spec: Desc.Term.ExprSpec;
}
model CreateTermDefResp {
  term_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}

/** Changes applied atomically to a Pool Description. */
model EditDescReq {
  decl?: Any.Desc.DeclSpec;
  def?: Desc.DefSpec;
}
model EditDescResp {
  desc_ptr: Any.Desc.RootPtr;
}

namespace Desc {
  /** Pool-specific batch of Type and Term changes. */
  model DefSpec {
    types?: Type.TypeSpec[];
    terms?: OrgLang.Pool.Term.TermSpec[];
  }
}
