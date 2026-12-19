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
  root_ptr: RootPtr;
}

/** Qualified execution name and expected revision supplied by a caller. */
model RootRef {
  exec_qn: Any.Uniqsym;
  exec_rn: Any.Revnum;
}
