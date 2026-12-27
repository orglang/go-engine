import "../../any/exec/root.tsp";
import "../../any/scalars.tsp";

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

/** Create or update one Position and its AgcyRoot assignment. */
model PosnSpec {
  posn_id: Any.Identity;
  agcy_ptr: Any.Exec.RootPtr;
}

/** Current Position state within its enclosing TeamRoot. */
model PosnRec {
  posn_id: Any.Identity;
  agcy_ptr: Any.Exec.RootPtr;
}

/** Add responsibility links to process executions and evaluations. */
model DutySpec {
  proc_exec: Any.Exec.RootPtr[];
  proc_evals: Any.Exec.EvalPtr[];
}

/** Complete current responsibility links for one Position. */
model DutyRec {
  team_ptr: Any.Exec.RootPtr;
  posn_id: Any.Identity;
  proc_exec: Any.Exec.RootPtr[];
  proc_evals: Any.Exec.EvalPtr[];
}
