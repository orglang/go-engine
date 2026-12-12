import "../any/desc/root.tsp";
import "../any/identifiers.tsp";
import "./type/def.tsp";
import "./type/dec.tsp";
import "./term/def.tsp";
import "./term/dec.tsp";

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
  spec: Term.DecSpec;
}
model CreateTermDeclarationResponse {
  term_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}
// A term can be created through either a declaration or a definition, in either order.
model CreateTermDefinitionRequest {
  term_name: Any.Symbol;
  spec: Term.DefinitionSpec;
}
model CreateTermDefinitionResponse {
  term_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
}

/** A Type entry changed as part of an atomic Description edit. */
model EditDescriptionTypeSpec {
  decl?: Type.SigSpec;
  def?: Type.DefSpec;
}

/** A Term entry changed as part of an atomic Description edit. */
model EditDescriptionTermSpec {
  decl?: Term.DecSpec;
  def?: Term.DefinitionSpec;
}

model EditDescriptionDefSpec {
  types?: EditDescriptionTypeSpec[];
  terms?: EditDescriptionTermSpec[];
}

/** Changes applied atomically to a Proc Description. */
model EditDescriptionRequest {
  decl?: Any.Desc.DeclSpec;
  imports?: Any.Desc.ImportSpec[];
  def?: EditDescriptionDefSpec;
}
model EditDescriptionResponse {
  desc_ptr: Any.Desc.RootPtr;
}
