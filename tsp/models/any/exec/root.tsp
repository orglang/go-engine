namespace OrgLang.Any.Exec;

/** Identity and revision of a process or pool execution aggregate. */
model RootRef {
  exec_id: string;
  exec_rn: int64;
}
