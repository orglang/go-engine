import "../../any/desc/root.tsp";
import "../../any/identifiers.tsp";
import "../type.tsp";
import "../term.tsp";

namespace OrgLang.Pool;

/** Changes applied atomically to a Pool Description. */
namespace Desc {
  /** Pool-specific batch of Type and Term changes. */
  model DefSpec {
    type_specs?: OrgLang.Pool.Type.TypeSpec[];
    term_specs?: OrgLang.Pool.Term.TermSpec[];
  }
}
