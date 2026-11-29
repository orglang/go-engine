import "../any/prog/root.tsp";
import "../any/term/var.tsp";
import "./type/def.tsp";

namespace OrgLang.Proc;

model CreateProgramRequest {
  prog_ns: string;
}

model CreateProgramResponse {
  prog_ref: Any.Prog.RootRef;
}

model CreateTypeDefinitionRequest {
  spec: Type.DefSpec;
}

model CreateTypeDefinitionResponse {
  type_id: string;
  prog_ref: Any.Prog.RootRef;
}

model CreateTermDeclarationRequest {
  @minLength(1)
  @maxLength(512)
  @pattern("^[0-9A-Za-z_-]+(\\.[0-9A-Za-z_-]+)*$")
  term_qn: string;
  liab_var: Any.Term.VarSpec;
  asset_vars: Any.Term.VarSpec[];
}

model CreateTermDeclarationResponse {
  term_id: string;
  prog_ref: Any.Prog.RootRef;
}
