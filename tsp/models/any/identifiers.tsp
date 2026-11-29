namespace OrgLang.Any;

/** API contract scalar for a non-empty symbol. */
@minLength(1)
@maxLength(128)
@pattern("^[0-9A-Za-z_-]+$")
scalar Symbol extends string;

/** API contract scalar for a non-empty, dot-separated unique symbol. */
@minLength(1)
@maxLength(512)
@pattern("^[0-9A-Za-z_-]+(\\.[0-9A-Za-z_-]+)*$")
scalar Uniqsym extends string;
