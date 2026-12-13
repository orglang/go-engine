import "../../any/desc/root.tsp";
import "../../any/identifiers.tsp";
import "../../any/term/var.tsp";
import "../type/def.tsp";
import "../type/decl.tsp";
import "../type.tsp";
import "../term/def.tsp";
import "../term/decl.tsp";

namespace OrgLang.Proc;

model TypeDeclReq {
  spec: Type.SigSpec;
}
model TypeDeclResp {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
model TypeDefReq {
  spec: Type.DefSpec;
}
model TypeDefResp {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
model TermDeclReq {
  term_name: Any.Symbol;
  liab_var: Any.Term.VarSpec;
  asset_vars: Any.Term.VarSpec[];
}
model TermDeclResp {
  term_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
// A term can be created through either a declaration or a definition, in either order.
model TermDefReq {
  term_name: Any.Symbol;
  spec: Term.DefSpec;
}
model TermDefResp {
  term_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}

/** Changes applied atomically to a Proc Description. */
model EditDescReq {
  decl?: Any.Desc.DeclSpec;
  def?: Desc.DefSpec;
}
model EditDescResp {
  desc_ptr: Any.Desc.RootPtr;
}

namespace Desc {
  /** Proc-specific batch of Type and Term changes. */
  model DefSpec {
    types?: Type.TypeSpec[];
    terms?: Term.TermSpec[];
  }
}
