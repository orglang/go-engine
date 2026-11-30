import "../../any/identifiers.tsp";
import "../../any/type/link.tsp";

namespace OrgLang.Pool.Type;

/** Pool type expression specification. Exactly one variant is serialized inline with its kind discriminator. */
@discriminated(#{ envelope: "none" })
union ExprSpec {
  one: OneSpec,
  link: LinkSpec,
  plus: PlusSpec,
  with: WithSpec,
  up: UpSpec,
  down: DownSpec,
}

model OneSpec {}
model LinkSpec {
  link: OrgLang.Any.Type.LinkSpec;
}
model PlusSpec {
  proc_qns: Any.Uniqsym[];
  cont_expr: ExprSpec;
}
model WithSpec {
  proc_qns: Any.Uniqsym[];
  cont_expr: ExprSpec;
}
model UpSpec {
  cont_expr: ExprSpec;
}
model DownSpec {
  cont_expr: ExprSpec;
}
