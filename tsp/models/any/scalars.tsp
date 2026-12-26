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

/** API contract scalar for an xid identity. */
@minLength(20)
@maxLength(20)
@pattern("^[0-9a-v]+$")
scalar Identity extends string;

/** API contract scalar for a positive description or execution aggregate revision. */
@minValue(1)
scalar Revnum extends int64;

/** API contract scalar for a content key. */
scalar Contkey extends int64;

/** API contract scalar for a password supplied as a secret. */
@minLength(1)
scalar Password extends string;
