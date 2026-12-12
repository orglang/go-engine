namespace OrgLang.Any.Imp;

/** Import a Description namespace under a local alias. */
model VarSpec {
  desc_ns: Any.Uniqsym;
  alias_name: Any.Symbol;
}
