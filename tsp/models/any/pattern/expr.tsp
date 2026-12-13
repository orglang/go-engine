import "../identifiers.tsp";

namespace OrgLang.Any.Pattern;

/** Pattern expression accepted by process matches. */
@discriminated(#{ envelope: "none" })
union ExprSpec {
  symbol: SymbolSpec,
}

model SymbolSpec {
  value: Any.Symbol;
}
