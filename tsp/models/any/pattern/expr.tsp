import "../identifiers.tsp";

namespace OrgLang.Any.Pattern;

/** Pattern expression specification. */
@discriminated(#{ envelope: "none" })
union ExprSpec {
  symbol: Any.Symbol,
}
