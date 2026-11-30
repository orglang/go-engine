import "../../any/prog/root.tsp";
import "../../any/identifiers.tsp";
import "./expr.tsp";
namespace OrgLang.Pool.Type;
model DefSpec { type_name: Any.Symbol; expr: ExprSpec; }
model DefSnap { type_id: Any.Identity; prog_ref: Any.Prog.RootRef; expr: ExprSpec; }
