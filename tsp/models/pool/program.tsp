import "../any/prog/root-ref.tsp";
import "./type/def.tsp";

namespace OrgLang.Pool;

model CreateProgramRequest {
  type_qn: string;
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
