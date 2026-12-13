import "../../any/desc/root.tsp";
import "../../any/identifiers.tsp";
import "../type.tsp";
import "../term.tsp";

namespace OrgLang.Proc;

/** Changes applied atomically to a Proc Description. */
namespace Desc {
  /** Proc-specific batch of Type and Term changes. */
  model DefSpec {
    type_specs?: OrgLang.Proc.Type.TypeSpec[];
    term_specs?: OrgLang.Proc.Term.TermSpec[];
  }
}
