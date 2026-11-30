import "../any/desc/root.tsp";
import "../any/identifiers.tsp";
import "../any/term/var.tsp";
import "./type/def.tsp";
import "./term/def.tsp";
namespace OrgLang.Proc;
model CreateDescriptionRequest {
  desc_ns: Any.Uniqsym;
}
model CreateDescriptionResponse {
  desc_ref: Any.Desc.RootRef;
}
model CreateTypeDefinitionRequest {
  spec: Type.DefSpec;
}
model CreateTypeDefinitionResponse {
  type_id: Any.Identity;
  desc_ref: Any.Desc.RootRef;
}
model CreateTermDeclarationRequest {
  term_name: Any.Symbol;
  liab_var: Any.Term.VarSpec;
  asset_vars: Any.Term.VarSpec[];
}
model CreateTermDeclarationResponse {
  term_id: Any.Identity;
  desc_ref: Any.Desc.RootRef;
}
model CreateTermDefinitionRequest {
  term_id: Any.Identity;
  spec: Term.DefinitionSpec;
}
model CreateTermDefinitionResponse {
  term_id: Any.Identity;
  desc_ref: Any.Desc.RootRef;
}
