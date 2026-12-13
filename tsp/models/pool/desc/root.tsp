import "../../any/desc/root.tsp";
import "../../any/identifiers.tsp";
import "../type.tsp";
import "../term.tsp";

namespace OrgLang.Pool;

/** Changes applied atomically to a Pool Description. */
namespace Desc {
  /** Pool-specific batch of Type and Term changes. */
  model DefSpec {
    types?: OrgLang.Pool.Type.TypeSpec[];
    terms?: OrgLang.Pool.Term.TermSpec[];
  }
}
