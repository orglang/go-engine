namespace OrgLang.Any;

/** A term name within its owning Program namespace. */
@minLength(1)
@maxLength(512)
@pattern("^[0-9A-Za-z_-]+(\\\\.[0-9A-Za-z_-]+)*$")
scalar TermName extends string;
