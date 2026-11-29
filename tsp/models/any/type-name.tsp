namespace OrgLang.Any;

/** A qualified Type name. */
@minLength(1)
@maxLength(512)
@pattern("^[0-9A-Za-z_-]+(\\\\.[0-9A-Za-z_-]+)*$")
scalar TypeQN extends string;
