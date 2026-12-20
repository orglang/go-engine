import "../identifiers.tsp";

namespace OrgLang.Any.Agcy;

/** Agency symbolic-name reference and optional expected revision. */
model RootRef {
  agcy_sn: Any.Symbol;
  agcy_rn?: Any.Revnum;
}

/** Stable Agency identity and current revision. */
model RootPtr {
  agcy_id: Any.Identity;
  agcy_rn: Any.Revnum;
}

/** Mutable Agency attributes. */
model RootSpec {
  agcy_sn: Any.Symbol;
}

/** Persisted Agency record. */
model RootRec {
  agcy_ptr: RootPtr;
  agcy_sn: Any.Symbol;
}
