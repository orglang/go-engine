namespace OrgLang.Any;

/** A Type reference qualified by the revision of its owning Program aggregate. */
model TypeRef {
  type_id: string;
  prog_rn: int64;
}
