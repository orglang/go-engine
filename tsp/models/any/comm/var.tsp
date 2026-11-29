import "../type.tsp";

namespace OrgLang.Any.Comm;

model VarRec {
  type_ref: TypeRef;
  comm_ph: string;
  expr_ck: int64;
}
