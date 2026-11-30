import "../identifiers.tsp";

namespace OrgLang.Any.Exec;

/** Identity and revision of a process or pool execution aggregate. */
model RootRef {
  exec_id: Any.Identity;
  exec_rn: Any.Seqnum;
}
