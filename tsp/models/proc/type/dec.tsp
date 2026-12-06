import "../../any/desc/root.tsp";
import "../../any/identifiers.tsp";
import "../../any/type/var.tsp";
namespace OrgLang.Proc.Type;
model SigSpec {
  type_name: Any.Symbol;
  vars: Any.Type.VarSpec[];
}
model DecSnap {
  type_id: Any.Identity;
  desc_ref: Any.Desc.RootRef;
  sig_ck: Any.Contkey;
  spec: SigSpec;
}
