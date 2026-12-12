import "../../any/identifiers.tsp";
import "../../any/desc/root.tsp";
import "../../any/term/var.tsp";
import "./def.tsp";

namespace OrgLang.Proc {
  model DecSpec {
    term_name: Any.Symbol;
    liab_var: Any.Term.VarSpec;
    asset_vars: Any.Term.VarSpec[];
  }

  model DecSnap {
    term_id: Any.Identity;
    desc_ptr: Any.Desc.RootPtr;
    term_qn: Any.Uniqsym;
    sig_ck: Any.Contkey;
  }
}

namespace OrgLang.Proc.Term {
  /** A Term declaration and/or definition included in an aggregate edit. */
  model TermSpec {
    term_name: Any.Symbol;
    decl?: OrgLang.Proc.DecSpec;
    def?: DefinitionSpec;
  }
}
