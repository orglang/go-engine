import "../../any/exec/root.tsp";
import "../../any/scalars.tsp";
import "./posn.tsp";

namespace OrgLang.Team.Exec;

/** Partial changes to a TeamRoot and its Positions. */
model TeamSpec {
  team_qn: Any.Uniqsym;
  positions: PosnSpec[];
}

/** Current TeamRoot state, including every Position. */
model TeamRec {
  team_ptr: Any.Exec.RootPtr;
  team_qn: Any.Uniqsym;
  positions: PosnRec[];
}
