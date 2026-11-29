import "../any/prog/root.tsp";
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
