import "../identifiers.tsp";

namespace OrgLang.Any.Exec;

/** Stable internal identity and current revision of an Execution aggregate. */
model RootPtr {
  exec_id: Any.Identity;
  exec_rn: Any.Revnum;
}

/** Identifies one Evaluation within an Execution aggregate. */
model EvalPtr {
  eval_id: Any.Identity;
  exec_ptr: RootPtr;
}

/** Qualified execution name and expected revision supplied by a caller. */
model RootRef {
  exec_qn: Any.Uniqsym;
  exec_rn: Any.Revnum;
}

/** Direct Execution import declaration. */
model DeclSpec {
  imp_vars?: VarSpec[];
}

/** Import another Execution under a local alias. */
model VarSpec {
  exec_id: Any.Identity;
  alias_name: Any.Symbol;
}

/** Provider Exchange declaration. */
model ExchSpec {
  exch_name: Any.Symbol;
  type_qn: Any.Uniqsym;
}
