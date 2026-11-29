import "../any/prog/root.tsp";
import "../any/identifiers.tsp";
import "../any/term-name.tsp";
import "../any/term/var.tsp";
import "./type/def.tsp";
namespace OrgLang.Proc;
model CreateProgramRequest { prog_ns: Any.Uniqsym; }
model CreateProgramResponse { prog_ref: Any.Prog.RootRef; }
model CreateTypeDefinitionRequest { spec: Type.DefSpec; }
model CreateTypeDefinitionResponse { type_id: string; prog_ref: Any.Prog.RootRef; }
model CreateTermDeclarationRequest { term_name: Any.TermName; liab_var: Any.Term.VarSpec; asset_vars: Any.Term.VarSpec[]; }
model CreateTermDeclarationResponse { term_id: string; prog_ref: Any.Prog.RootRef; }
