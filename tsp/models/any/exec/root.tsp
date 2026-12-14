import "../identifiers.tsp";

namespace OrgLang.Any.Exec;

/** Stable internal identity and current revision of an Execution aggregate. */
model RootPtr {
  exec_id: Any.Identity;
  exec_rn: Any.Revnum;
}

/** Qualified execution name and expected revision supplied by a caller. */
model RootRef {
  exec_qn: Any.Uniqsym;
  exec_rn: Any.Revnum;
}

