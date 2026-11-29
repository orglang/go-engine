namespace OrgLang.Any;

/** A reference to a Term qualified by the revision of its owning Program aggregate. */
model TermRef {
  term_id: string;
  prog_rn: int64;
}
