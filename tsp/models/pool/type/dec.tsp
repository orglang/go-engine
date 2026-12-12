import "../../any/desc/root.tsp";
import "../../any/identifiers.tsp";
import "../../any/type/var.tsp";
import "./def.tsp";

namespace OrgLang.Pool.Type;

model SigSpec {
  type_name: Any.Symbol;
  vars: Any.Type.VarSpec[];
}

/** A Type declaration and/or definition included in an aggregate edit. */
model TypeSpec {
  decl?: SigSpec;
  def?: DefSpec;
}

model DecSnap {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
  sig_ck: Any.Contkey;
  spec: SigSpec;
}
