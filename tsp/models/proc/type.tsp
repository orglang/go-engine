import "./type/decl.tsp";
import "./type/def.tsp";

namespace OrgLang.Proc.Type;

/** Type declaration and/or definition included in an aggregate edit. */
model TypeSpec {
  decl?: SigSpec;
  def?: DefSpec;
}
