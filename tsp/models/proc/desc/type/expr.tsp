import "../../../any/identifiers.tsp";

namespace OrgLang.Proc.Desc.Type;

/** Process type expression specification. Exactly one variant is serialized inline with its kind discriminator. */
@discriminated(#{ envelope: "none" })
union ExprSpec {
  one: OneSpec,
  link: LinkSpec,
  tensor: TensorSpec,
  lolli: LolliSpec,
  plus: PlusSpec,
  with: WithSpec,
  up: UpSpec,
  down: DownSpec,
}

model OneSpec {}
model LinkSpec {
  type_qn: Any.Uniqsym;
}
model TensorSpec {
  val_expr: ExprSpec;
  cont_expr: ExprSpec;
}
model LolliSpec {
  val_expr: ExprSpec;
  cont_expr: ExprSpec;
}
model PlusSpec {
  choice_exprs: Record<ExprSpec>;
}
model WithSpec {
  choice_exprs: Record<ExprSpec>;
}
model UpSpec {
  cont_expr: ExprSpec;
}
model DownSpec {
  cont_expr: ExprSpec;
}
