import "../../any/desc/root.tsp";
import "../../any/identifiers.tsp";
import "../../any/term/var.tsp";
import "../type/def.tsp";
import "../type/decl.tsp";
import "../type/spec.tsp";
import "../term/def.tsp";
import "../term/decl.tsp";

namespace OrgLang.Proc;

model CreateDescriptionRequest {
  desc_ns: Any.Uniqsym;
}
model CreateDescriptionResponse {
  desc_ptr: Any.Desc.RootPtr;
}
model CreateTypeDeclarationRequest {
  spec: Type.SigSpec;
}
model CreateTypeDeclarationResponse {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
model CreateTypeDefinitionRequest {
  spec: Type.DefSpec;
}
model CreateTypeDefinitionResponse {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
model CreateTermDeclarationRequest {
  term_name: Any.Symbol;
  liab_var: Any.Term.VarSpec;
  asset_vars: Any.Term.VarSpec[];
}
model CreateTermDeclarationResponse {
  term_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
// A term can be created through either a declaration or a definition, in either order.
model CreateTermDefinitionRequest {
  term_name: Any.Symbol;
  spec: Term.DefSpec;
}
model CreateTermDefinitionResponse {
  term_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}

/** Changes applied atomically to a Proc Description. */
model EditDescriptionRequest {
  decl?: Any.Desc.DeclSpec;
  def?: Desc.DefSpec;
}
model EditDescriptionResponse {
  desc_ptr: Any.Desc.RootPtr;
}

namespace Desc {
  /** Proc-specific batch of Type and Term changes. */
  model DefSpec {
    types?: Type.TypeSpec[];
    terms?: Term.TermSpec[];
  }
}
