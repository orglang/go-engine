namespace OrgLang.Any.Term;

/** Communication variable specification used by Term declarations. */
model VarSpec {
  @minLength(1)
  comm_ph: string;
  @minLength(1)
  @maxLength(512)
  @pattern("^[0-9A-Za-z_-]+(\\.[0-9A-Za-z_-]+)*$")
  type_qn: string;
}
