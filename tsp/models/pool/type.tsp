import "./type/decl.tsp";
import "./type/def.tsp";

namespace OrgLang.Pool.Type;

/** Type declaration and/or definition included in an aggregate edit. */
model TypeSpec {
  type_decl?: SigSpec;
  type_def?: DefSpec;
}
